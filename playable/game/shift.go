package game

import "encoding/json"

// Only the current visit can accept events. A completed visit stays available
// for its transcript and the eventual independent performance review.
type Shift struct {
	*Visit
	previous []*Visit
}

var appointments = [...]func() *Patient{Nora, Eli}

func NewShift() *Shift {
	return &Shift{Visit: New(appointments[0]())}
}

func (s *Shift) HasNext() bool { return len(s.previous)+1 < len(appointments) }

func (s *Shift) Visits() []*Visit {
	return append(append([]*Visit{}, s.previous...), s.Visit)
}

func (s *Shift) Apply(e Event) bool {
	if e.Action == "new" {
		if s.Step != Complete || e.Value != nil || e.Time <= 0 {
			return false
		}
		*s = *NewShift()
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

// A completion event is the boundary between appointments. This keeps older
// Nora-only saves playable, including one that ended on her closing screen.
func (s *Shift) Save() ([]byte, error) {
	events := []Event{}
	for _, v := range s.Visits() {
		events = append(events, v.events...)
	}
	return json.Marshal(events)
}

func RestoreShift(data []byte) (*Shift, error) {
	s := NewShift()
	if err := replay(data, s.Apply); err != nil {
		return nil, err
	}
	return s, nil
}
