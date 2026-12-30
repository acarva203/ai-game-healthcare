package game

import (
	"encoding/json"
	"fmt"
)

type Step string

const (
	Desk        Step = "desk"
	File        Step = "file"
	Preview     Step = "preview"
	Intro       Step = "intro"
	Opening     Step = "opening"
	ExtraReply  Step = "chair" // keep the existing bookmark value for Nora
	FollowUp    Step = "followUp"
	Reply       Step = "reply"
	Intake      Step = "intake"
	Diagnosis   Step = "diagnosis"
	Plan        Step = "plan"
	Outcome     Step = "outcome"
	Goodbye     Step = "goodbye"
	Voicemail   Step = "voicemail"
	Callback    Step = "callback"
	CallReply   Step = "callReply"
	Handover    Step = "handover"
	ReturnVisit Step = "returnVisit"
	Complete    Step = "complete"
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
	Message        []string
	MorningEnd     int
	SourceOpen     bool
	Update         *HospitalUpdate
	Transcript     []Line
	LastReply      string
	Decisions      []Decision
	returnStep     Step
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
	case Callback:
		return v.Patient.Salvage.Responses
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
	explanations := v.Expanded
	if v.Step == Diagnosis || v.Step == Plan {
		source = v.Tab
	} else if v.Step == Callback {
		source = "note"
		if v.SourceOpen {
			source = "source"
		}
		explanations = [2]bool{}
	}
	v.Decisions = append(v.Decisions, Decision{
		Step: v.Step, Index: index, Line: selected.Line, Time: when,
		Heard: len(v.Transcript), Source: source, ExplanationsOpen: explanations,
	})
	v.Transcript = append(v.Transcript, Line{"You", selected.Line})
	// A later message is separate from what the clinician heard in the room.
	delayed := v.Patient.VoicemailDay != "" && (v.Step == Diagnosis || v.Step == Plan)
	if !delayed {
		v.narrate(selected.Action)
		v.patientSays(selected.Reply)
		v.narrate(selected.After)
	}

	switch v.Step {
	case Diagnosis:
		v.Step = Plan
	case Plan:
		if delayed {
			diagnosis := v.Decisions[len(v.Decisions)-2]
			v.Message = []string{v.Patient.Diagnosis[diagnosis.Index].Reply, selected.Reply}
			v.Step = Voicemail
			break
		}
		v.Booking = selected.Booking
		v.Update = selected.Update
		if v.Patient.Salvage != nil {
			v.narrate(v.Patient.Departure)
		}
		v.Step = Outcome
	case Callback:
		v.Update = selected.Update
		v.Step = CallReply
	default:
		v.Step = Reply
		if selected.Next == "followUp" {
			v.Step = ExtraReply
		}
	}
	return true
}

// The preview contains the recommendations but never a clinical decision.
// Checking it mid-conversation must return to the same line or choice.
func (v *Visit) CanCheckChart() bool {
	switch v.Step {
	case Intro, Opening, ExtraReply, FollowUp:
		return v.Patient.ChartFirst
	}
	return false
}

var nextStep = map[Step]Step{
	Desk: File, File: Intro, Preview: Intro, Intro: Opening, ExtraReply: FollowUp,
	Reply: Intake, Intake: Diagnosis, Outcome: Goodbye, Goodbye: Complete, Voicemail: Complete,
	CallReply: Handover, Handover: ReturnVisit, ReturnVisit: Goodbye,
}

// Next is the forward action, or empty when a response is needed.
func (v *Visit) Next() Step {
	if v.Patient.ChartFirst {
		switch v.Step {
		case File:
			return Preview
		case Preview:
			if v.returnStep != "" {
				return v.returnStep
			}
		case Reply:
			return Diagnosis
		}
	}
	if v.Step == Outcome {
		switch {
		case v.Update != nil:
			return Handover
		case v.Patient.Salvage != nil:
			return Callback
		case v.Patient.Goodbye == "":
			return Complete
		}
	}
	return nextStep[v.Step]
}

func (v *Visit) advance(action Step) bool {
	if action == Preview && v.CanCheckChart() {
		v.returnStep, v.Step = v.Step, Preview
		return true
	}
	if v.Step == File && action == Desk {
		v.Step = Desk
		return true
	}
	if action == "" || action != v.Next() {
		return false
	}
	if v.Step == Preview && v.returnStep != "" {
		v.Step, v.returnStep = v.returnStep, ""
		return true
	}
	switch action {
	case Intro:
		v.narrate(v.Patient.Arrival)
		v.narrate(v.Patient.Ticket)
		v.patientSays(v.Patient.Greeting)
	case Callback:
		call := v.Patient.Salvage
		v.MorningEnd = len(v.Transcript)
		v.narrate(call.CallTime + " · Phone call")
		v.patientSays(call.Words)
	case Handover:
		v.narrate("Hospital update · " + v.Update.When)
		v.Transcript = append(v.Transcript, v.Update.Lines...)
	case ReturnVisit:
		v.narrate(v.Patient.Salvage.Return)
		v.patientSays(v.Patient.Opening[v.Decisions[0].Index].Recall)
	case Goodbye:
		if v.Update != nil {
			v.narrate(v.Update.Action)
			v.patientSays(v.Update.Last)
		} else {
			v.narrate(v.Patient.Departure)
			v.patientSays(v.Patient.Goodbye)
		}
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
	deciding := v.Step == Diagnosis || v.Step == Plan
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
		if (!deciding && v.Step != Preview) || !ok || index < 0 || index >= len(v.Expanded) {
			return false
		}
		v.Expanded[index] = !v.Expanded[index]
	case "source":
		if e.Value != nil || (v.Step != Callback && v.Step != CallReply) {
			return false
		}
		v.SourceOpen = !v.SourceOpen
	case "transcript":
		if e.Value != nil {
			return false
		}
		switch v.Step {
		case Intro, Opening, ExtraReply, FollowUp, Reply, Intake, Outcome, Goodbye, ReturnVisit:
			v.TranscriptOpen = !v.TranscriptOpen
		default:
			return false
		}
	case "tab":
		tab, ok := e.Value.(string)
		if !deciding || !ok || (tab != "intake" && tab != "transcript" && tab != "reference") {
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
