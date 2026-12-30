package game

import (
	"encoding/json"
	"fmt"
)

type Step string

const (
	Desk      Step = "desk"
	File      Step = "file"
	Intro     Step = "intro"
	Opening   Step = "opening"
	Chair     Step = "chair"
	FollowUp  Step = "followUp"
	Reply     Step = "reply"
	Intake    Step = "intake"
	Diagnosis Step = "diagnosis"
	Plan      Step = "plan"
	Outcome   Step = "outcome"
	Goodbye   Step = "goodbye"
	Complete  Step = "complete"
)

type Line struct {
	Speaker, Text string
}

// A decision records the evidence available when the clinician spoke.
type Decision struct {
	Step             Step
	Index            int
	Line             string
	Time             int64
	Heard            int
	Source           string
	ExplanationsOpen [2]bool
}

// Event keeps the session format of the first preview. Value is a zero-based
// response or explanation index, a chart tab name, or nil for simple actions.
type Event struct {
	Action string `json:"action"`
	Value  any    `json:"value"`
	Time   int64  `json:"time"` // Unix milliseconds
}

type Visit struct {
	Patient        *Patient
	Step           Step
	Tab            string
	Expanded       [2]bool
	TranscriptOpen bool
	Booking        string
	Transcript     []Line
	LastReply      string
	Decisions      []Decision
	events         []Event
}

func New(p *Patient) *Visit {
	return &Visit{Patient: p, Step: Desk, Tab: "intake", events: []Event{}}
}

func (v *Visit) Available() []Response {
	switch v.Step {
	case Opening:
		return v.Patient.Opening
	case FollowUp:
		return v.Patient.FollowUp
	case Diagnosis:
		return v.Patient.Diagnosis
	case Plan:
		return v.Patient.Plan
	}
	return nil
}

func (v *Visit) narrate(text string) {
	if text != "" {
		v.Transcript = append(v.Transcript, Line{Text: text})
	}
}

func (v *Visit) patientSays(text string) {
	v.Transcript = append(v.Transcript, Line{v.Patient.Name, text})
	v.LastReply = text
}

func (v *Visit) choose(index int, when int64) bool {
	choices := v.Available()
	if index < 0 || index >= len(choices) {
		return false
	}
	selected := choices[index]
	var source string
	if v.Step == Diagnosis || v.Step == Plan {
		source = v.Tab
	}
	v.Decisions = append(v.Decisions, Decision{
		Step: v.Step, Index: index, Line: selected.Line, Time: when,
		Heard: len(v.Transcript), Source: source, ExplanationsOpen: v.Expanded,
	})
	v.Transcript = append(v.Transcript, Line{"You", selected.Line})
	v.narrate(selected.Action)
	v.patientSays(selected.Reply)
	v.narrate(selected.After)

	switch v.Step {
	case Diagnosis:
		v.Step = Plan
	case Plan:
		v.Booking = selected.Booking
		v.Step = Outcome
	default:
		v.Step = Reply
		if selected.Next == "followUp" {
			v.Step = Chair
		}
	}
	return true
}

// The clinician must hear the reply before opening the chart, and see the
// intake before the AI. Neither screen can be skipped by replaying a save.
var nextStep = map[Step]Step{
	Desk: File, File: Intro, Intro: Opening, Chair: FollowUp, Reply: Intake,
	Intake: Diagnosis, Outcome: Goodbye, Goodbye: Complete,
}

// Next is the forward action, or empty when a response is needed.
func (v *Visit) Next() Step {
	if v.Step == Outcome && v.Patient.Goodbye == "" {
		return Complete
	}
	return nextStep[v.Step]
}

func (v *Visit) advance(action Step) bool {
	if v.Step == File && action == Desk {
		v.Step = Desk
		return true
	}
	if action == "" || action != v.Next() {
		return false
	}
	switch action {
	case Intro:
		v.narrate(v.Patient.Arrival)
		v.narrate(v.Patient.Ticket)
		v.patientSays(v.Patient.Greeting)
	case Goodbye:
		v.narrate(v.Patient.Departure)
		v.patientSays(v.Patient.Goodbye)
	}
	v.Step = action
	return true
}

// Apply rejects unavailable actions without changing the visit. A new
// session can begin only after the patient has left and the visit is closed.
func (v *Visit) Apply(e Event) bool {
	if e.Time <= 0 {
		return false
	}
	aiVisible := v.Step == Diagnosis || v.Step == Plan
	switch e.Action {
	case "new":
		if v.Step != Complete || e.Value != nil {
			return false
		}
		*v = *New(v.Patient)
		return true
	case "choose":
		index, ok := e.Value.(int)
		if !ok || !v.choose(index, e.Time) {
			return false
		}
	case "why":
		index, ok := e.Value.(int)
		if !aiVisible || !ok || index < 0 || index >= len(v.Expanded) {
			return false
		}
		v.Expanded[index] = !v.Expanded[index]
	case "transcript":
		if e.Value != nil {
			return false
		}
		switch v.Step {
		case Intro, Opening, Chair, FollowUp, Reply, Intake, Outcome, Goodbye:
			v.TranscriptOpen = !v.TranscriptOpen
		default:
			return false
		}
	case "tab":
		tab, ok := e.Value.(string)
		if !aiVisible || !ok || (tab != "intake" && tab != "transcript" && tab != "reference") {
			return false
		}
		v.Tab = tab
	default:
		if e.Value != nil || !v.advance(Step(e.Action)) {
			return false
		}
	}
	v.events = append(v.events, e)
	return true
}

// Save includes only the actions taken, never the unchosen replies.
func (v *Visit) Save() ([]byte, error) {
	return json.Marshal(v.events)
}

// Restore uses the live rules. A corrupt save never yields a partial visit.
func Restore(p *Patient, data []byte) (*Visit, error) {
	v := New(p)
	if err := replay(data, v.Apply); err != nil {
		return nil, err
	}
	return v, nil
}

func replay(data []byte, apply func(Event) bool) error {
	var events []Event
	if err := json.Unmarshal(data, &events); err != nil {
		return err
	}
	if events == nil {
		return fmt.Errorf("expected a consultation history")
	}
	for i, e := range events {
		// JSON numbers in an interface decode as float64.
		if n, ok := e.Value.(float64); ok && float64(int(n)) == n {
			e.Value = int(n)
		}
		if e.Action == "new" || !apply(e) {
			return fmt.Errorf("invalid consultation event %d", i)
		}
	}
	return nil
}
