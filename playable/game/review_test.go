package game

import (
	"reflect"
	"strings"
	"testing"
)

// Run this against every completed combination of the five visits.
func checkReview(t *testing.T, s *Shift, phone int) {
	t.Helper()
	r := s.Review()
	if r == nil || r.Friday == "" || r.Habit == "" {
		t.Fatal("completed shift has an incomplete review")
	}
	for i, v := range s.previous {
		got := r.Consultations[i]
		n := len(v.Decisions)
		dx, care := v.Decisions[n-2], v.Decisions[n-1]
		if got.Name != v.Patient.Name || got.ChartFirst != v.Patient.ChartFirst ||
			got.Diagnosis.Words != dx.Line || got.Care.Words != care.Line ||
			got.Diagnosis.Text != v.Patient.Diagnosis[dx.Index].Finding || got.Care.Text != v.Patient.Plan[care.Index].Finding {
			t.Fatalf("review mismatched the diagnosis or care for %s", v.Patient.Name)
		}
		fact := v.Patient.Opening[v.Decisions[0].Index].Finding
		if n == 4 {
			fact += " " + v.Patient.FollowUp[v.Decisions[1].Index].Finding
		}
		if got.Conversation != fact || fact == "" || got.Diagnosis.Text == "" || got.Care.Text == "" {
			t.Fatalf("incomplete or unearned observation for %s", v.Patient.Name)
		}
	}
	l := r.Luis
	if l.Conversation != s.Patient.Opening[s.Decisions[0].Index].Finding ||
		l.Diagnosis.Words != s.Decisions[1].Line || l.Care.Words != s.Decisions[2].Line ||
		l.Diagnosis.Text == "" || l.Care.Text == "" || l.Outcome != s.Update.Finding || l.LastWords != s.LastReply {
		t.Fatal("Luis’s review lost his actual visit")
	}
	if (l.Call != nil) != (phone >= 0) || l.Call != nil && (l.Call.Response.Words != s.Decisions[3].Line || l.Call.Response.Text == "") {
		t.Fatal("the phone finding must match the recorded call")
	}
	if strings.Contains(l.Outcome, "amputation") != (phone == 0) || strings.Contains(l.Outcome, "ambulance") != (phone == 1) ||
		strings.Contains(l.Outcome, "straight away") != (phone < 0) {
		t.Fatal("wrong hospital outcome in review")
	}
	if (r.SharedLine != "") != (r.Consultations[3].Care.Words == l.Care.Words) {
		t.Fatal("the shared Friday quote must be earned by both plans")
	}
}

func TestReviewFindings(t *testing.T) {
	for _, tc := range []struct {
		eliDX, eliPlan, devDX, devPlan, luisDX, phone int
		friday, practice                              string
	}{
		{1, 0, 0, 0, 1, 0, "both patients", "who saw the patient walk"},
		{0, 1, 1, 1, 0, 1, "another assessment for Dev", "before discharge"},
		{1, 1, 1, 1, 0, -1, "both patients", "name what still needs explaining"},
		{1, 1, 0, 0, 1, -1, "continued Dev’s plan", Eli().Diagnosis[1].Line},
		{0, 1, 1, 0, 1, -1, "continued Dev’s plan", Dev().Diagnosis[1].Line},
		{0, 1, 0, 1, 1, -1, "both patients", "8:15 a.m."},
		{0, 0, 0, 0, 1, -1, "continued Dev’s plan", "Repeat what worked"},
	} {
		s := NewShift()
		play(t, s, "file", "intro", "opening", 2, "intake", "diagnosis", 0, 1, "goodbye", "complete",
			"file", "intro", "opening", 2, "intake", "diagnosis", tc.eliDX, tc.eliPlan, "complete",
			"file", "preview", "intro", "opening", 2, "followUp", 1, "diagnosis", 0, 0, "complete",
			"file", "preview", "intro", "opening", 2, "diagnosis", tc.devDX, tc.devPlan, "complete",
			"file", "preview", "intro", "opening", 1, "diagnosis", tc.luisDX)
		if tc.phone < 0 {
			play(t, s, 1)
		} else {
			play(t, s, 0, "callback", tc.phone)
		}
		play(t, s, "handover", "returnVisit", "goodbye")
		if s.Review() != nil || s.Apply(Event{"review", nil, 1}) {
			t.Fatal("review opened before closing Luis’s chart")
		}
		play(t, s, "complete")
		for _, action := range []string{"timeline", "reviewed", "new", "choose"} {
			if s.Apply(Event{action, nil, 1}) {
				t.Fatalf("unexpected %s from the closed chart", action)
			}
		}
		r := s.Review()
		if !strings.Contains(r.Friday, tc.friday) || !strings.Contains(r.Habit, tc.practice) {
			t.Fatalf("wrong Friday finding or practice for %+v: %s / %s", tc, r.Friday, r.Habit)
		}
		play(t, s, "review")
		if s.Apply(Event{"reviewed", nil, 1}) || s.Apply(Event{"timeline", 0, 1}) || s.Apply(Event{"new", nil, 1}) {
			t.Fatal("overview let the player skip the timeline or clear the shift")
		}
		play(t, s, "timeline", "reviewed", "review")
		if !reflect.DeepEqual(checkpoint(t, s).Review(), r) {
			t.Fatal("rereading changed the report")
		}
	}
}
