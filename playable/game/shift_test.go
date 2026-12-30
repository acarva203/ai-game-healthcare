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

func TestShiftRoutes(t *testing.T) {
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
				if s.Step != Reply || s.Next() != Diagnosis || s.TranscriptOpen || s.Booking != "" || !s.HasNext() {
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
				if s.Step != Desk || s.Patient.ID != "dev" || !s.HasNext() || len(s.previous) != 3 ||
					!reflect.DeepEqual(s.previous[:2], monday.previous) || !slices.Equal(s.previous[2].Message, want) {
					t.Fatal("completed Wednesday save did not retain earlier visits at Dev’s file")
				}
				if len(s.Message) != 0 || len(s.Transcript) != 0 || s.TranscriptOpen || s.Expanded != [2]bool{} || len(s.Decisions) != 0 {
					t.Fatal("Dev inherited evidence or choices from another visit")
				}
				checkFridayRoutes(t, s)
			}
		}
	}
}

// The completed visits are read-only. Branch each possible Wednesday ending
// into Dev’s twelve routes without replaying the earlier visits to start each one.
func checkFridayRoutes(t *testing.T, friday *Shift) {
	t.Helper()
	p := friday.Patient
	for opener := range 3 {
		for diagnosis := range 2 {
			for plan := range 2 {
				s := &Shift{Visit: New(p), previous: friday.previous}
				play(t, s, "file", "preview", "intro", "opening", opener)
				if s.Step != Reply || s.LastReply != p.Opening[opener].Reply || s.Next() != Diagnosis {
					t.Fatalf("wrong reply to Dev’s opening %d", opener)
				}
				play(t, s, "diagnosis", diagnosis)
				if s.Step != Plan || s.LastReply != p.Diagnosis[diagnosis].Reply || len(s.Message) != 0 {
					t.Fatal("Dev must answer the diagnosis before the player chooses a plan")
				}
				play(t, s, plan)
				want := p.Plan[plan]
				if s.Step != Outcome || s.LastReply != want.Reply || s.Next() != Complete ||
					len(s.Decisions) != 3 || s.Transcript[len(s.Transcript)-1] != (Line{Text: want.After}) {
					t.Fatalf("wrong outcome for Dev’s plan %d", plan)
				}
				play(t, s, "complete")
				s = checkpoint(t, s)
				if s.Step != Desk || s.Patient.ID != "luis" || s.HasNext() || len(s.previous) != 4 ||
					!reflect.DeepEqual(s.previous[:3], friday.previous) || s.previous[3].LastReply != want.Reply ||
					s.TranscriptOpen || len(s.Transcript) != 0 || len(s.Decisions) != 0 || s.Expanded != [2]bool{} {
					t.Fatal("the four-visit save must resume at Luis’s file with the earlier records intact")
				}
				checkLuisRoutes(t, s)
			}
		}
	}
}

// Every route to Luis allows either diagnosis and all three courses of care.
// Share the four immutable records. Test save replay separately at every step.
func checkLuisRoutes(t *testing.T, afterDev *Shift) {
	t.Helper()
	p := afterDev.Patient
	for opener := range 3 {
		for diagnosis := range 2 {
			for phone := -1; phone < 2; phone++ {
				s := &Shift{Visit: New(p), previous: afterDev.previous}
				play(t, s, "file", "preview", "intro", "opening", opener, "diagnosis", diagnosis)
				if s.Step != Plan || s.LastReply != p.Diagnosis[diagnosis].Reply || len(s.Available()) != 2 {
					t.Fatal("diagnosis must change Luis’s understanding and leave both plans available")
				}
				want := p.Plan[1].Update
				if phone == -1 {
					play(t, s, 1)
					if s.Next() != Handover || s.MorningEnd != 0 || len(s.Decisions) != 3 {
						t.Fatal("assessment should go straight to the hospital update")
					}
				} else {
					play(t, s, 0, "callback")
					if s.Update != nil || s.LastReply != p.Salvage.Words || len(s.Available()) != 2 {
						t.Fatal("discharge needs a second decision before any outcome")
					}
					play(t, s, phone)
					response := p.Salvage.Responses[phone]
					if s.Step != CallReply || s.LastReply != response.Reply || len(s.Decisions) != 4 || s.Decisions[2].Index != 0 {
						t.Fatal("callback must retain the discharge and show Luis’s reply")
					}
					want = response.Update
				}
				if s.Update == nil || s.Update != want {
					t.Fatal("wrong hospital update")
				}
				play(t, s, "handover", "returnVisit")
				if s.LastReply != p.Opening[opener].Recall {
					t.Fatal("follow-up did not recall the opening conversation")
				}
				play(t, s, "goodbye", "complete")
				if s.Step != Complete || s.LastReply != want.Last || !slices.Equal(s.previous, afterDev.previous) {
					t.Fatal("incorrect last line or changed earlier visit")
				}
				checkReview(t, s, phone)
			}
		}
	}
}

func TestCompletedShift(t *testing.T) {
	s := NewShift()
	if s.Results() != nil {
		t.Fatal("empty shift generated results")
	}
	play(t, s, "file", "intro", "opening", 1, "intake", "diagnosis", 0, 1, "goodbye", "complete",
		"file", "intro", "opening", 2, "intake", "diagnosis", 0, 0, "complete",
		"file", "preview", "intro", "opening", 0, "diagnosis", 1, 0, "complete",
		"file", "preview", "intro", "opening", 2, "diagnosis", 0, 0, "complete")
	for index, path := range [][]any{{1}, {0, "callback", "source", 0}, {0, "callback", 1}} {
		run := checkpoint(t, s)
		play(t, run, "file", "preview", "intro", "opening", 2, "diagnosis", 1)
		play(t, run, path...)
		play(t, run, "handover", "returnVisit", "goodbye")
		if run.Results() != nil {
			t.Fatal("summary generated before the last chart closed")
		}
		play(t, run, "complete")
		run = checkpoint(t, run)
		summary := run.Results()
		want := []string{"immediate_assessment", "amputation", "callback_rescue"}[index]
		if summary == nil || len(summary.Visits) != 5 || summary.Outcome != want || summary.Visits["luis"].Callback != index ||
			summary.Visits["luis"].Source != []int{0, 1, 0}[index] || summary.Habit != []string{"compare_accounts", "verify_source", "act_before_discharge"}[index] {
			t.Fatalf("invalid completed summary for route %d: %+v", index, summary)
		}
		if len(run.Visits()) != 5 || !reflect.DeepEqual(s.previous, run.previous) {
			t.Fatal("lost earlier visits after closing the chart")
		}
		before := run.Visits()
		for _, action := range []string{"review", "timeline", "review", "timeline", "reviewed", "review", "timeline", "reviewed"} {
			play(t, run, action)
			run = checkpoint(t, run)
			if run.DisplayStep() != Step(action) || !reflect.DeepEqual(run.Visits(), before) {
				t.Fatalf("reading %s changed the completed record or lost the page", action)
			}
		}
		if !reflect.DeepEqual(summary, run.Results()) {
			t.Fatal("review navigation changed shared choices")
		}
		play(t, run, "new")
		if run.Results() != nil {
			t.Fatal("previous results survived restart")
		}
		if !reflect.DeepEqual(run, NewShift()) {
			t.Fatal("restart did not clear all five visits")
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
