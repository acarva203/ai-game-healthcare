package game

import "encoding/json"

const (
	Overview Step = "review"
	Timeline Step = "timeline"
	Reviewed Step = "reviewed"
)

// Reading the review never changes a visit or adds a clinical decision.
type Shift struct {
	*Visit
	previous     []*Visit
	reviewEvents []Event
}

var appointments = [...]func() *Patient{Nora, Eli, Mina, Dev, Luis}

func NewShift() *Shift {
	return &Shift{Visit: New(appointments[0]())}
}

func (s *Shift) HasNext() bool { return len(s.previous)+1 < len(appointments) }

func (s *Shift) Visits() []*Visit {
	return append(append([]*Visit{}, s.previous...), s.Visit)
}

// The final visit stays complete throughout the read-only review.
func (s *Shift) DisplayStep() Step {
	if n := len(s.reviewEvents); n > 0 {
		return Step(s.reviewEvents[n-1].Action)
	}
	return s.Step
}

func (s *Shift) Apply(e Event) bool {
	if s.Step == Complete {
		if e.Value != nil || e.Time <= 0 {
			return false
		}
		current := s.DisplayStep()
		switch Step(e.Action) {
		case Overview:
			if current != Complete && current != Timeline && current != Reviewed {
				return false
			}
		case Timeline:
			if current != Overview {
				return false
			}
		case Reviewed:
			if current != Timeline {
				return false
			}
		case "new":
			if current != Reviewed {
				return false
			}
			*s = *NewShift()
			return true
		default:
			return false
		}
		s.reviewEvents = append(s.reviewEvents, e)
		return true
	}
	if !s.Visit.Apply(e) {
		return false
	}
	if s.Step == Complete && s.HasNext() {
		s.previous = append(s.previous, s.Visit)
		s.Visit = New(appointments[len(s.previous)]())
	}
	return true
}

// A completion event is the boundary between appointments. Saves from
// shorter builds resume at the next file on the desk.
func (s *Shift) Save() ([]byte, error) {
	events := []Event{}
	for _, v := range s.Visits() {
		events = append(events, v.events...)
	}
	return json.Marshal(append(events, s.reviewEvents...))
}

func RestoreShift(data []byte) (*Shift, error) {
	s := NewShift()
	if err := replay(data, s.Apply); err != nil {
		return nil, err
	}
	return s, nil
}
