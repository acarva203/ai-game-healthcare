package game

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestScript(t *testing.T) {
	checkScript(t, Nora(), "01-nora.md")
	checkScript(t, Eli(), "02-eli.md")
}

func checkScript(t *testing.T, p *Patient, filename string) {
	t.Helper()
	data, err := os.ReadFile("../../planning/patients/" + filename)
	if err != nil {
		t.Fatal(err)
	}
	script := strings.ReplaceAll(string(data), "”\n>\n> “", " ")
	for _, group := range [][]Response{p.Opening, p.FollowUp, p.Diagnosis, p.Plan} {
		for _, r := range group {
			if strings.Contains(r.Line, "?") || !strings.Contains(script, "“"+r.Line+"”") || !strings.Contains(script, r.Reply) {
				t.Errorf("unexpected response in the consultation: %+v", r)
			}
		}
	}
}

func TestConsultations(t *testing.T) {
	p := Nora()
	for _, route := range [][2]int{{0, 0}, {0, 1}, {1, -1}, {2, -1}} {
		for diagnosis := range 2 {
			for plan := range 2 {
				for why := range 4 {
					name := fmt.Sprintf("opening%d/followUp%d/diagnosis%d/plan%d/why%d", route[0], route[1], diagnosis, plan, why)
					t.Run(name, func(t *testing.T) {
						playVisit(t, p, route[0], route[1], diagnosis, plan, why)
					})
				}
			}
		}
	}
}

func playVisit(t *testing.T, p *Patient, opening, followUp, diagnosis, plan, why int) {
	t.Helper()
	v := New(p)
	check := func(allowed bool, action string, value any) {
		t.Helper()
		before := v.Step
		e := Event{Action: action, Value: value, Time: int64(len(v.events) + 1)}
		if got := v.Apply(e); got != allowed {
			t.Fatalf("%s: Apply(%+v) = %t, want %t", before, e, got, allowed)
		}
		// A reload can occur after any input. Replaying must give exactly
		// the same transcript, evidence, available replies and audit trail.
		saved, err := v.Save()
		if err != nil {
			t.Fatal(err)
		}
		restored, err := Restore(p, saved)
		if err != nil || !reflect.DeepEqual(restored, v) {
			t.Fatalf("resume after %s at %s: %v\n%s", action, before, err, saved)
		}
	}
	step := func(action string) { t.Helper(); check(true, action, nil) }
	choose := func(i int) { t.Helper(); check(true, "choose", i) }
	block := func(action string, value any) {
		t.Helper()
		length := len(v.events)
		check(false, action, value)
		if len(v.events) != length {
			t.Fatal("rejected event was recorded")
		}
	}
	replies := func(group []Response, index int) {
		t.Helper()
		for i, r := range group {
			if slices.Contains(v.Transcript, Line{p.Name, r.Reply}) != (i == index) {
				t.Fatalf("unexpected transcript for reply %q", r.Reply)
			}
		}
		if index >= 0 && v.LastReply != group[index].Reply {
			t.Fatalf("wrong latest reply %q", v.LastReply)
		}
	}
	block("diagnosis", nil)
	block("choose", 0)
	step("file")
	step("desk")
	step("file")
	block("intake", nil)
	step("intro")
	if v.LastReply != p.Greeting {
		t.Fatal("missing greeting")
	}
	step("opening")
	if len(v.Available()) != 3 {
		t.Fatal("expected three opening lines")
	}
	block("choose", -1)
	block("choose", 3)
	block("choose", "0")
	choose(opening)
	replies(p.Opening, opening)
	if opening == 0 {
		block("intake", nil)
		step("followUp")
		if len(v.Available()) != 2 {
			t.Fatal("expected two follow-up lines")
		}
		choose(followUp)
	}
	replies(p.FollowUp, followUp)
	block("opening", nil)
	block("why", 0)
	block("choose", 0)
	step("intake")
	block("why", 1)
	block("tab", "reference")
	block("choose", 0)
	step("diagnosis")
	if v.Expanded != [2]bool{} {
		t.Fatal("explanations already shown")
	}
	before := len(v.Decisions)
	if why&1 != 0 {
		check(true, "why", 0)
	}
	if why&2 != 0 {
		check(true, "why", 1)
	}
	check(true, "tab", "reference")
	check(true, "tab", "transcript")
	block("tab", "unavailable")
	block("why", 2)
	wantOpen := [2]bool{why&1 != 0, why&2 != 0}
	if len(v.Decisions) != before || v.Expanded != wantOpen || !slices.Equal(v.Available(), p.Diagnosis) {
		t.Fatal("reading the chart changed a decision")
	}
	choose(diagnosis)
	replies(p.Diagnosis, diagnosis)
	if !slices.Equal(v.Available(), p.Plan) {
		t.Fatal("wrong plan responses")
	}
	block("diagnosis", nil)
	check(true, "tab", "intake")
	check(true, "why", 0)
	block("goodbye", nil)
	choose(plan)
	replies(p.Plan, plan)
	if v.Step != Outcome || slices.Contains(v.Transcript, Line{p.Name, p.Goodbye}) {
		t.Fatal("skipped patient reaction")
	}
	block("choose", 1-plan)
	block("complete", nil)
	block("new", nil)
	step("goodbye")
	if v.LastReply != p.Goodbye {
		t.Fatal("missing goodbye")
	}
	step("complete")
	if v.Step != Complete || len(v.Available()) != 0 || len(v.Decisions) != before+2 {
		t.Fatal("wrong end state")
	}
	for _, d := range v.Decisions {
		if v.Transcript[d.Heard] != (Line{"You", d.Line}) {
			t.Errorf("decision doesn't match the spoken line: %+v", d)
		}
	}
	if v.Decisions[before].ExplanationsOpen != wantOpen || v.Decisions[before+1].ExplanationsOpen != v.Expanded {
		t.Fatal("decision evidence overwritten")
	}
	if v.Decisions[0].Source != "" || v.Decisions[before].Source != "transcript" || v.Decisions[before+1].Source != "intake" {
		t.Fatal("each decision should retain the chart source available when spoken")
	}
	block("file", nil)
	step("new")
	if !reflect.DeepEqual(v, New(p)) {
		t.Fatal("new session should be empty")
	}
}

func TestRejectInvalidHistories(t *testing.T) {
	p := Nora()
	for _, data := range []string{
		`null`, `{}`, `[null]`, `[{"action":"file"}]`,
		`[{"action":"plan","value":0,"time":1}]`,
		`[{"action":"file","time":1},{"action":"diagnosis","time":2}]`,
		`[{"action":"file","time":1},{"action":"intro","time":2},{"action":"opening","time":3},{"action":"choose","value":0.5,"time":4}]`,
	} {
		if _, err := Restore(p, []byte(data)); err == nil {
			t.Errorf("restored invalid history %s", data)
		}
	}
}
