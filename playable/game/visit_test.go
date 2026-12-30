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
	checkScript(t, Mina(), "03-mina.md")
	checkScript(t, Dev(), "04-dev.md")
	checkScript(t, Luis(), "05-luis.md")
}

func checkScript(t *testing.T, p *Patient, filename string) {
	t.Helper()
	data, err := os.ReadFile("../../planning/patients/" + filename)
	if err != nil {
		t.Fatal(err)
	}
	script := strings.NewReplacer("”\n>\n> “", " ", "**", "").Replace(string(data))
	groups := [][]Response{p.Opening, p.FollowUp, p.Diagnosis, p.Plan}
	if p.Salvage != nil {
		groups = append(groups, p.Salvage.Responses)
	}
	for _, group := range groups {
		for _, r := range group {
			if strings.Contains(r.Line, "?") || !strings.Contains(script, "“"+r.Line+"”") || !strings.Contains(script, r.Reply) || !strings.Contains(script, r.Recall) {
				t.Errorf("unexpected response in the consultation: %+v", r)
			}
			if r.Update != nil {
				for _, line := range r.Update.Lines {
					if !strings.Contains(script, line.Text) {
						t.Errorf("unexpected hospital update: %q", line.Text)
					}
				}
				if !strings.Contains(script, r.Update.Last) {
					t.Errorf("unexpected final line: %q", r.Update.Last)
				}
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

// Every pause point must be recoverable. In particular, checking the source
// cannot undo the morning plan or count as a response to the phone call.
func TestLuisDecisionBoundaries(t *testing.T) {
	p := Luis()
	if p.Plan[0].Line != Dev().Plan[0].Line {
		t.Fatal("both Friday visits should offer the same printout response first")
	}
	for opener := range 3 {
		for dx := range 2 {
			for phone := -1; phone < 2; phone++ {
				v := New(p)
				step := func(action string, value any) {
					t.Helper()
					if !v.Apply(Event{action, value, int64(len(v.events) + 1)}) {
						t.Fatalf("%s rejected at %s", action, v.Step)
					}
					saved, err := v.Save()
					if err != nil {
						t.Fatal(err)
					}
					restored, err := Restore(p, saved)
					if err != nil || !reflect.DeepEqual(restored, v) {
						t.Fatalf("reload at %s failed: %v", v.Step, err)
					}
					v = restored
				}
				reject := func(events ...Event) {
					t.Helper()
					for _, e := range events {
						if v.Apply(e) {
							t.Fatalf("accepted out-of-order input %+v", e)
						}
					}
				}
				finish := Event{"complete", nil, 1}
				source := Event{"source", nil, 1}
				call := Event{"callback", nil, 1}
				update := Event{"handover", nil, 1}
				retry := Event{"new", nil, 1}
				step("file", nil)
				reject(Event{"intro", nil, 1})
				step("preview", nil)
				reject(Event{"choose", 1, 1}, Event{"diagnosis", nil, 1}, source)
				step("why", dx)
				step("intro", nil)
				step("opening", nil)
				step("choose", opener)
				step("diagnosis", nil)
				step("choose", dx)
				reject(call, update, source)
				var outcome string
				if phone < 0 {
					step("choose", 1)
					reject(call, retry, finish)
					outcome = "went straight from the clinic"
				} else {
					step("choose", 0)
					reject(update, retry, finish)
					morning := slices.Clone(v.Transcript)
					step("callback", nil)
					reject(update, retry, finish, call, Event{"choose", 2, 1}, Event{"source", 1, 1})
					step("source", nil)
					if !v.SourceOpen || v.Step != Callback || len(v.Decisions) != 3 || !slices.Equal(morning, v.Transcript[:v.MorningEnd]) {
						t.Fatal("checking the source must leave the call open and morning visit intact")
					}
					wantSource := "source"
					if dx == 0 {
						step("source", nil)
						wantSource = "note"
					}
					step("choose", phone)
					reject(Event{"choose", 1 - phone, 1}, finish, call, retry)
					if d := v.Decisions[3]; d.Source != wantSource || d.Heard != len(morning)+2 || d.Step != Callback || v.Transcript[d.Heard] != (Line{"You", d.Line}) {
						t.Fatal("wrong evidence recorded on the call")
					}
					outcome = [2]string{"left leg amputated below the knee", "comes back to the hospital by ambulance"}[phone]
				}
				step("handover", nil)
				reject(retry, call, source, finish, Event{"goodbye", nil, 1})
				var story string
				for _, line := range v.Transcript {
					story += line.Text
				}
				if !strings.Contains(story, outcome) || strings.Contains(story, "He keeps his leg.") != (phone != 0) ||
					strings.Contains(story, "amputated") != (phone == 0) || strings.Contains(story, p.Salvage.Words) != (phone >= 0) {
					t.Fatalf("wrong course of care with diagnosis %d, call %d", dx, phone)
				}
				step("returnVisit", nil)
				reject(finish, retry, call)
				step("transcript", nil)
				step("goodbye", nil)
				reject(retry, update)
				step("complete", nil)
			}
		}
	}
}

func TestMinaChartOrder(t *testing.T) {
	shift := &Shift{Visit: New(Mina())}
	reject := func(events ...Event) {
		t.Helper()
		for _, e := range events {
			before, _ := shift.Visit.Save()
			if shift.Apply(e) {
				t.Fatalf("accepted %+v out of order", e)
			}
			v, err := Restore(Mina(), before)
			if err != nil || !reflect.DeepEqual(v, shift.Visit) {
				t.Fatal("a blocked action altered the chart or the visit")
			}
		}
	}
	resume := func() {
		t.Helper()
		saved, _ := shift.Visit.Save()
		restored, err := Restore(Mina(), saved)
		if err != nil || !reflect.DeepEqual(restored, shift.Visit) {
			t.Fatalf("resume at %s: %v", shift.Step, err)
		}
		shift.Visit = restored
	}
	play(t, shift, "file")
	reject(Event{"intro", nil, 1}, Event{"why", 0, 1})
	play(t, shift, "preview")
	if shift.Step != Preview || len(shift.Available()) != 0 || shift.Next() != Intro || len(shift.Transcript) != 0 ||
		shift.Expanded != [2]bool{} || shift.LastReply != "" || len(shift.Decisions) != 0 {
		t.Fatal("the first chart must contain no conversation, choices or open explanations")
	}
	reject(Event{"diagnosis", nil, 1}, Event{"choose", 0, 1}, Event{"tab", "transcript", 1}, Event{"transcript", nil, 1})
	play(t, shift, Event{"why", 1, 2}, Event{"why", 0, 3})
	resume()
	play(t, shift, "intro", "transcript")
	for _, step := range []Step{Intro, Opening, ExtraReply, FollowUp} {
		lines, decisions := slices.Clone(shift.Transcript), slices.Clone(shift.Decisions)
		if shift.Step != step || !shift.CanCheckChart() {
			t.Fatalf("expected access to the chart at %s", step)
		}
		play(t, shift, "preview")
		reject(Event{"diagnosis", nil, 3}, Event{"choose", 1, 4}, Event{"complete", nil, 4})
		resume()
		if shift.Next() != step || shift.Expanded != [2]bool{true, true} {
			t.Fatal("wrong return point or lost reasoning")
		}
		play(t, shift, string(step))
		if shift.Step != step || !shift.TranscriptOpen || !slices.Equal(lines, shift.Transcript) || !slices.Equal(decisions, shift.Decisions) {
			t.Fatal("checking the chart changed what was said")
		}
		reject(Event{"diagnosis", nil, 4})
		switch step {
		case Intro:
			play(t, shift, "opening")
		case Opening:
			play(t, shift, 2)
		case ExtraReply:
			play(t, shift, "followUp")
		case FollowUp:
			play(t, shift, 1)
		}
	}
	reject(Event{"intake", nil, 5}, Event{"choose", 0, 6})
	play(t, shift, "diagnosis", Event{"why", 0, 7}, Event{"tab", "transcript", 8}, 0)
	resume()
	if d := shift.Decisions[2]; d.ExplanationsOpen != [2]bool{false, true} || d.Source != "transcript" {
		t.Fatal("did not retain the evidence visible during diagnosis")
	}
	play(t, shift, 1)
	resume()
	if shift.Step != Voicemail || !slices.Equal(shift.Message, []string{shift.Patient.Diagnosis[0].Reply, shift.Patient.Plan[1].Reply}) {
		t.Fatal("Wednesday’s message did not survive reload")
	}
}
