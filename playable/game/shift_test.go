package game

import (
	"reflect"
	"slices"
	"testing"
)

func play(t *testing.T, s *Shift, inputs ...any) {
	t.Helper()
	for _, input := range inputs {
		e := Event{Time: 1}
		switch value := input.(type) {
		case string:
			e.Action = value
		case int:
			e.Action, e.Value = "choose", value
		case Event:
			e = value
		}
		if !s.Apply(e) {
			t.Fatalf("unexpected rejection of %+v for %s at %s", e, s.Patient.Name, s.Step)
		}
	}
}

func checkpoint(t *testing.T, s *Shift) *Shift {
	t.Helper()
	data, err := s.Save()
	if err != nil {
		t.Fatal(err)
	}
	copy, err := RestoreShift(data)
	if err != nil || !reflect.DeepEqual(s, copy) {
		t.Fatalf("lost state for %s at %s on reload: %v", s.Patient.Name, s.Step, err)
	}
	return copy
}

func TestMondayRoutes(t *testing.T) {
	for _, start := range [][]any{{0, "followUp", 0}, {0, "followUp", 1}, {1}, {2}} {
		for noraDX := range 2 {
			for noraPlan := range 2 {
				s := NewShift()
				play(t, s, "file", "intro", "opening")
				play(t, s, start...)
				play(t, s, "intake", "transcript", "diagnosis", Event{"why", 0, 2}, Event{"tab", "reference", 3}, noraDX, noraPlan, "goodbye")
				nora := s.Visit
				play(t, s, "complete")
				if s.Step != Desk || s.Patient.Name != "Eli" || s.Tab != "intake" || s.TranscriptOpen || s.Expanded != [2]bool{} || len(s.Transcript) != 0 || len(s.Decisions) != 0 {
					t.Fatal("next file must start an independent afternoon visit")
				}
				if s.Apply(Event{"new", nil, 4}) || s.Apply(Event{"transcript", nil, 4}) {
					t.Fatal("desk allowed a reset or transcript action between visits")
				}
				for opener := range 3 {
					for dx := range 2 {
						for plan := range 2 {
							run := checkpoint(t, s)
							play(t, run, "file", "desk", "file", "intro", "transcript", "opening", opener)
							if run.Step != Reply || run.LastReply != run.Patient.Opening[opener].Reply || !run.TranscriptOpen || len(run.Decisions) != 1 {
								t.Fatal("incorrect opening exchange")
							}
							play(t, run, "intake")
							if run.Patient.Intake[2][1] != "School shift 6 a.m. to 1 p.m. Prefers appointments after 2 p.m." ||
								slices.Contains(run.Transcript, Line{"Eli", run.Patient.Opening[2].Reply}) != (opener == 2) {
								t.Fatal("written hours and spoken hours must remain distinct")
							}
							if run.Apply(Event{"why", 0, 5}) || run.Apply(Event{"choose", 1, 6}) {
								t.Fatal("made a decision before the AI reveal")
							}
							play(t, run, "transcript", "diagnosis", Event{"why", 1, 7}, Event{"tab", "transcript", 8}, dx)
							run = checkpoint(t, run)
							if run.Step != Plan || run.LastReply != run.Patient.Diagnosis[dx].Reply || run.Booking != "" || run.TranscriptOpen {
								t.Fatal("the diagnosis should affect the reply only")
							}
							play(t, run, plan)
							if run.Step != Outcome || run.LastReply != run.Patient.Plan[plan].Reply || run.Booking != [2]string{"Tuesday, 3:15 p.m.", "Tuesday, 8:15 a.m."}[plan] || len(run.Decisions) != 3 {
								t.Fatal("wrong appointment or reaction")
							}
							eli := run.Visit
							play(t, run, "complete")
							run = checkpoint(t, run)
							if run.Step != Desk || run.Patient.ID != "mina" || len(run.Visits()) != 3 ||
								!reflect.DeepEqual(run.Visits()[0], nora) || !reflect.DeepEqual(run.Visits()[1], eli) {
								t.Fatal("completed Monday save did not preserve both visits at Mina’s desk")
							}
							checkTuesdayRoutes(t, run)
						}
					}
				}
			}
		}
	}
}

// Every possible Monday continues through four conversations, two diagnoses
// and two plans. The message can reveal details the player never heard before.
func checkTuesdayRoutes(t *testing.T, monday *Shift) {
	t.Helper()
	for _, opener := range [][]any{{0}, {1}, {2, "followUp", 0}, {2, "followUp", 1}} {
		for dx := range 2 {
			for plan := range 2 {
				s := checkpoint(t, monday)
				play(t, s, "file", "preview", "intro", "opening")
				play(t, s, opener...)
				p := s.Patient
				if s.Step != Reply || s.Next() != Diagnosis || s.TranscriptOpen || s.Booking != "" || s.HasNext() {
					t.Fatal("incorrect return to Tuesday’s chart")
				}
				heard := len(s.Transcript)
				last := s.LastReply
				play(t, s, "diagnosis", dx)
				if s.Step != Plan || len(s.Message) != 0 || s.LastReply != last || len(s.Transcript) != heard+1 {
					t.Fatal("voicemail leaked into the consultation")
				}
				play(t, s, plan)
				want := []string{p.Diagnosis[dx].Reply, p.Plan[plan].Reply}
				if s.Step != Voicemail || !slices.Equal(s.Message, want) || len(s.Available()) != 0 ||
					len(s.Transcript) != heard+2 || s.LastReply != last || s.Next() != Complete {
					t.Fatalf("incorrect Wednesday message for %v, %d, %d", opener, dx, plan)
				}
				for _, d := range s.Decisions {
					if s.Transcript[d.Heard] != (Line{"You", d.Line}) {
						t.Fatal("recorded evidence does not match the choice")
					}
				}
				if s.Apply(Event{"new", nil, 5}) || s.Apply(Event{"choose", 0, 6}) {
					t.Fatal("voicemail accepted a decision or early restart")
				}
				play(t, s, "complete")
				s = checkpoint(t, s)
				if s.Step != Complete || !reflect.DeepEqual(s.previous, monday.previous) || !slices.Equal(s.Message, want) {
					t.Fatal("completed shift lost a visit or voicemail")
				}
				play(t, s, "new")
				if !reflect.DeepEqual(s, NewShift()) {
					t.Fatal("restart did not clear all three visits")
				}
			}
		}
	}
}

func TestNoraOnlySave(t *testing.T) {
	nora := New(Nora())
	for _, e := range []Event{
		{"file", nil, 1}, {"intro", nil, 2}, {"opening", nil, 3}, {"choose", 2, 4},
		{"intake", nil, 5}, {"diagnosis", nil, 6}, {"choose", 0, 7}, {"choose", 1, 8},
		{"goodbye", nil, 9}, {"complete", nil, 10},
	} {
		if !nora.Apply(e) {
			t.Fatal(e)
		}
		data, err := nora.Save()
		if err != nil {
			t.Fatal(err)
		}
		s, err := RestoreShift(data)
		if err != nil || !reflect.DeepEqual(s.Visits()[0], nora) {
			t.Fatalf("cannot resume Nora at %s", nora.Step)
		}
		if nora.Step == Complete && (s.Step != Desk || s.Patient.Name != "Eli") {
			t.Fatal("completed Nora save must open on Eli’s file")
		}
	}
}
