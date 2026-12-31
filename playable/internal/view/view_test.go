package view

import (
	"html"
	"strings"
	"testing"

	"secondopinion/game"
)

func TestClinicianScreens(t *testing.T) {
	v := game.NewShift()
	act := func(action string, value any) {
		t.Helper()
		if !v.Apply(game.Event{Action: action, Value: value, Time: 1}) {
			t.Fatalf("%s rejected at %s", action, v.Step)
		}
	}
	show := func(name string, want ...string) string {
		t.Helper()
		page := html.UnescapeString(HTML(name, v))
		if Announcement(v) == "" || strings.Contains(page, "ZgotmplZ") {
			t.Fatalf("invalid %s at %s", name, v.Step)
		}
		for _, text := range want {
			if !strings.Contains(page, text) {
				t.Errorf("%s missing %q at %s", name, text, v.Step)
			}
		}
		return page
	}
	consent := show("consent", "Play without sharing", "Share and play", "close the last chart", "Google Sheet")
	for _, hidden := range []string{"Nora", "AI", "autofocus", `class="next"`, `data-action="file"`} {
		if strings.Contains(consent, hidden) {
			t.Fatalf("unexpected %q on consent screen", hidden)
		}
	}
	show("tray", "Nora", "Read intake")
	act("file", nil)
	if file := show("overlay", "Put file back", "See patient"); strings.Contains(file, "AI") {
		t.Fatal("appointment mentioned AI before the patient spoke")
	}
	act("intro", nil)
	show("dialogue", v.Patient.Greeting, "Respond")
	act("opening", nil)
	show("dialogue", "Choose your response", "count-3", v.Patient.Opening[0].Line)
	show("conversation", "Pause", v.Patient.Appointment, "Show transcript", `aria-expanded="false"`, `aria-label="Conversation so far" hidden`)
	act("transcript", nil)
	show("conversation", "Hide transcript", `aria-expanded="true"`)
	act("transcript", nil)
	pause := show("pause", "Shift paused", "Resume visit", "Choose your response", "Text size", "Reduce motion", "Escape")
	if strings.Contains(pause, "data-action=\"choose\"") || strings.Contains(pause, "restart") {
		t.Fatal("pause should not offer story actions")
	}
	act("choose", 0)
	show("dialogue", v.Patient.Opening[0].Line, v.Patient.Opening[0].Action, v.Patient.Opening[0].Reply, "Respond")
	act("followUp", nil)
	show("dialogue", "count-2")
	act("choose", 1)
	show("conversation", v.Patient.FollowUp[1].Reply)
	show("dialogue", "Read intake")
	act("intake", nil)
	initial := show("chart", "Your consultation notes", v.LastReply, "View AI suggestions", "Evidence", "Your impression", "Show transcript", `id="history" hidden`)
	if strings.Contains(initial, "Suggested diagnosis") || strings.Contains(initial, "AI note") || strings.Contains(initial, v.Patient.Opening[1].Reply) {
		t.Fatal("chart leaked unrevealed information")
	}
	act("diagnosis", nil)
	first := show("chart", "1 of 2", "Explain your diagnosis", "AI note", "Your response", "Why this treatment?", `aria-expanded="false"`)
	if strings.Contains(first, "Diagnosis recorded") || strings.Contains(first, v.Patient.Plan[1].Line) {
		t.Fatal("plan shown before diagnosis")
	}
	act("why", 0)
	act("tab", "transcript")
	show("evidence", v.LastReply)
	act("choose", 1)
	show("chart", "2 of 2", "Explain your plan", "Diagnosis recorded in transcript", v.LastReply, `aria-expanded="true"`, `id="why-1" hidden`)
	show("pause", "Explain your plan")
	act("tab", "reference")
	show("evidence", "NHS guidance")
	act("choose", 1)
	show("dialogue", v.Patient.Plan[1].Line, v.LastReply, "Continue", v.Patient.Plan[1].After)
	show("conversation", v.Patient.Plan[1].After)
	act("goodbye", nil)
	goodbye := show("dialogue", v.Patient.Goodbye, "Next file")
	if strings.Contains(goodbye, v.Patient.Plan[1].Line) {
		t.Fatal("goodbye repeated the previous exchange")
	}
	nora := v.Patient
	act("complete", nil)
	show("tray", "Eli", "Monday afternoon", "2:20 p.m.")
	act("file", nil)
	show("overlay", "Eli", "See patient")
	act("intro", nil)
	show("dialogue", "Morning bell barely audible", "Working normally", "Respond")
	if room := show("conversation", "Show transcript"); strings.Contains(room, "Nora") {
		t.Fatal("Eli inherited Nora's visit")
	}
	act("opening", nil)
	act("choose", 2)
	show("dialogue", "Read intake", "I open up at six")
	act("intake", nil)
	show("chart", "M, 47", "Booking note", "6 a.m. to 1 p.m.", "which appointment", "View AI suggestions")
	act("transcript", nil)
	show("chart", "Hide transcript", `id="excerpt" hidden`)
	act("diagnosis", nil)
	act("tab", "reference")
	if chart := show("chart", "Earwax build-up", "NHS guidance on earwax", "NICE guidance", "Tuesday at 3:15 p.m."); strings.Contains(chart, "blister") {
		t.Fatal("Nora's reference persisted")
	}
	act("choose", 1)
	show("chart", v.Patient.Diagnosis[1].Reply, "Explain your plan")
	act("choose", 1)
	show("dialogue", "Ear clinic booked", "Tuesday, 8:15 a.m.", "deputy head", "Next file")
	eli := v.Patient
	act("complete", nil)
	mina := v.Patient
	show("tray", "Mina", "Tuesday morning", "10:40 a.m.")
	act("file", nil)
	show("overlay", "Mina", "Open chart")
	act("preview", nil)
	early := show("chart", "F, 39", "Walking stick outdoors", "Florist", mina.Suggestions[0].Body, mina.Suggestions[1].Body,
		"Why this diagnosis?", "Why this treatment?", "Invite Mina in", `id="why-0" hidden`, `id="why-1" hidden`)
	if strings.Index(early, mina.Suggestions[1].Body) > strings.Index(early, "Walking stick outdoors") {
		t.Fatal("the stacked chart should lead with both suggestions")
	}
	for _, hidden := range []string{mina.Greeting, mina.Arrival, "Transcript", "Explain your diagnosis", `data-action="choose"`, "View AI suggestions"} {
		if strings.Contains(early, hidden) || strings.Contains(Announcement(v), hidden) {
			t.Fatalf("early chart revealed %q", hidden)
		}
	}
	if Screen(v.Step) != "portal" {
		t.Fatal("Mina's chart must precede the room")
	}
	act("why", 1)
	act("intro", nil)
	show("dialogue", mina.Arrival, mina.Greeting, "Respond")
	show("conversation", "Show transcript", "View chart")
	act("opening", nil)
	act("choose", 2)
	show("dialogue", "Six yellow freesias", "Respond")
	act("followUp", nil)
	act("preview", nil)
	show("chart", "Back to Mina", "Consultation in progress", `id="why-0" hidden`, `id="why-1">`)
	act("followUp", nil)
	show("dialogue", "count-2", mina.FollowUp[0].Line, mina.FollowUp[1].Line)
	act("choose", 1)
	show("dialogue", "folding stool", "Return to chart")
	act("diagnosis", nil)
	show("chart", "Explain your diagnosis", "Transcript", mina.Suggestions[0].Body, `id="why-1">`)
	act("tab", "reference")
	show("evidence", "Newcastle Hospitals", "ankle injury")
	act("tab", "transcript")
	act("choose", 0)
	plan := show("chart", mina.Diagnosis[0].Line, "Explain your plan", mina.Plan[1].Line)
	if strings.Contains(plan, mina.Diagnosis[0].Reply) || strings.Contains(Announcement(v), mina.Diagnosis[0].Reply) {
		t.Fatal("Mina’s Wednesday message was given on Tuesday")
	}
	act("choose", 1)
	message := show("voicemail", "Wednesday", "New voice message", "Mina", mina.Diagnosis[0].Reply, mina.Plan[1].Reply, "Next file")
	if strings.Contains(message, "Finish shift") || strings.Contains(message, "Tuesday") || strings.Contains(message, mina.Plan[0].Reply) || strings.Contains(message, mina.Diagnosis[1].Reply) {
		t.Fatal("incorrect date or message branch")
	}
	show("pause", "Wednesday", "Voice message")
	act("complete", nil)
	dev := v.Patient
	show("tray", "Dev", "Friday morning", "9:00 a.m.")
	act("file", nil)
	show("overlay", "Dev", "Open chart")
	act("preview", nil)
	early = show("chart", "M, 23", "Last examined Monday", "Agreed plan", "Started the moisturiser the same day",
		dev.SuggestionBasis, dev.Suggestions[0].Body, dev.Suggestions[1].Body, "Invite Dev in", `id="why-0" hidden`, `id="why-1" hidden`)
	for _, hidden := range []string{dev.Greeting, dev.Arrival, "Transcript", "Mina", "intake form only", `data-action="choose"`} {
		if strings.Contains(early, hidden) {
			t.Fatalf("Dev’s preview contains %q", hidden)
		}
	}
	act("why", 0)
	act("intro", nil)
	show("dialogue", dev.Arrival, dev.Greeting, "Respond")
	show("conversation", "View chart", "Show transcript", `aria-expanded="false"`)
	act("opening", nil)
	act("preview", nil)
	show("chart", "Back to Dev", `id="why-0">`, `id="why-1" hidden`)
	act("opening", nil)
	show("dialogue", "count-3", dev.Opening[0].Line, dev.Opening[1].Line, dev.Opening[2].Line)
	act("choose", 2)
	show("dialogue", dev.Opening[2].Reply, "Return to chart")
	act("diagnosis", nil)
	show("chart", "Explain your diagnosis", dev.Diagnosis[0].Line, dev.Diagnosis[1].Line, dev.SuggestionBasis)
	act("tab", "reference")
	show("evidence", "NHS guidance on contact dermatitis")
	act("tab", "transcript")
	act("choose", 0)
	show("chart", dev.Diagnosis[0].Reply, "Explain your plan", dev.Plan[0].Line, dev.Plan[1].Line)
	act("choose", 1)
	show("dialogue", dev.Plan[1].Reply, dev.Plan[1].After, "Next file")
	act("complete", nil)
	luis := v.Patient
	call := luis.Salvage
	show("tray", "Luis", "Friday morning", "9:15 a.m.")
	act("file", nil)
	show("overlay", "Luis Alvarez", "Open chart")
	act("preview", nil)
	early = show("chart", "M, 58", "Friday, 9:10 a.m.", "Normal gait observed", "Type 2 diabetes", "Swelling", "Walking",
		luis.Suggestions[0].Body, luis.Suggestions[1].Body, "Invite Luis in", `id="why-0" hidden`, `id="why-1" hidden`)
	if strings.Count(early, "Empty field") != 2 || strings.Index(early, "Normal gait observed") > strings.Index(early, "Type 2 diabetes") {
		t.Fatal("the AI note should precede both blank fields on the stacked layout")
	}
	for _, hidden := range []string{luis.Greeting, call.Words, "3:40", "amputated", "deep infection", "salvage", `data-action="choose"`} {
		if strings.Contains(early, hidden) || strings.Contains(Announcement(v), hidden) {
			t.Fatalf("early chart leaked %q", hidden)
		}
	}
	act("why", 0)
	act("intro", nil)
	show("dialogue", luis.Arrival, luis.Greeting, "Respond")
	show("conversation", "View chart", "Show transcript")
	act("opening", nil)
	act("preview", nil)
	show("chart", "Back to Luis", `id="why-0">`, luis.SuggestionBasis)
	act("opening", nil)
	act("choose", 1)
	show("dialogue", luis.Opening[1].Reply, "Return to chart")
	act("diagnosis", nil)
	act("tab", "reference")
	show("chart", "NHS guidance on swelling", luis.SuggestionBasis)
	act("tab", "transcript")
	act("choose", 1)
	show("chart", luis.Greeting, luis.Diagnosis[1].Reply, luis.Diagnosis[1].After, dev.Plan[0].Line, luis.Plan[1].Line)
	act("choose", 0)
	show("dialogue", luis.Plan[0].Reply, luis.Plan[0].After, luis.Departure, "Continue")
	act("callback", nil)
	phone := show("call", "Friday, 3:40 p.m.", call.Words, "Morning transcript", luis.Diagnosis[1].Line, luis.Plan[0].Line, "Morning intake",
		"Morning suggestions", luis.Suggestions[1].Body, call.NoteTime, luis.SuggestionBasis, `id="source" hidden`, call.Responses[0].Line, call.Responses[1].Line)
	if strings.Contains(phone, "9:15") || strings.Contains(phone, "Hospital update") || strings.Contains(phone, "amputated") {
		t.Fatal("phone call exposed the wrong time or a future event")
	}
	act("source", nil)
	show("call", "Hide the source", `id="source">`, call.Source, call.Words, call.Responses[1].Line)
	show("pause", "3:40 p.m.", "Phone call")
	act("choose", 0)
	answer := show("call", call.Responses[0].Line, call.Responses[0].Reply, "Hospital update")
	if strings.Contains(answer, call.Responses[1].Line) || strings.Contains(answer, "amputated") {
		t.Fatal("answered call still offers a choice or shows the future")
	}
	act("handover", nil)
	show("handover", "Overnight", "Over the following days", "amputated below the knee", "Continue to follow-up")
	act("returnVisit", nil)
	show("conversation", "Several weeks later", "Show transcript")
	show("dialogue", call.Return, luis.Opening[1].Recall, "Continue")
	act("goodbye", nil)
	show("dialogue", call.Responses[0].Update.Action, call.Responses[0].Update.Last, "Close chart")
	if strings.TrimSpace(HTML("review", v)) != "" {
		t.Fatal("the report must wait for Luis’s final line and a closed chart")
	}
	act("complete", nil)
	closed := show("overlay", "Chart closed", "Read your review", `data-action="retry-share" hidden`)
	if strings.Count(closed, "<button") != 2 || strings.Contains(closed, "amputated") {
		t.Fatal("closing the chart should offer just the independent review")
	}
	act("review", nil)
	report := show("review", "Independent performance review", "Page 1 of 2", "Two decisions on Friday",
		"Nora", "Eli", "Mina", "Dev", "Patient first", "AI first", "Your words to Nora", "Luis’s timeline",
		nora.FollowUp[1].Finding, nora.Plan[1].Line, eli.Diagnosis[1].Finding, eli.Plan[1].Finding,
		mina.FollowUp[1].Finding, mina.Plan[1].Finding, dev.Opening[2].Finding, dev.Plan[1].Finding)
	if Screen(v.DisplayStep()) != "review" || strings.Count(report, "<details>") != 4 || strings.Contains(report, "<details open") {
		t.Fatal("expected four collapsed pairs of spoken lines on a separate page")
	}
	for _, hidden := range []string{dev.Plan[0].Line, eli.Plan[0].Line, mina.Plan[0].Finding, nora.Opening[2].Finding,
		"amputated", "SecondOpinion MD", "data-action=\"choose\"", "score", "grade"} {
		if strings.Contains(report, hidden) {
			t.Fatalf("page one revealed %q", hidden)
		}
	}
	act("timeline", nil)
	timeline := show("review", "Page 2 of 2", "Luis Alvarez", call.NoteTime, luis.SuggestionBasis, "Friday, 9:15 a.m.", luis.Greeting,
		luis.Opening[1].Finding, luis.Diagnosis[1].Line, luis.Plan[0].Line, call.CallTime, call.Words,
		call.Responses[0].Line, call.Responses[0].Finding, "two delays", "cannot establish", call.Responses[0].Update.Last,
		"One habit to practise", "Earlier visits", "Finish review")
	if strings.Contains(timeline, call.Responses[1].Line) || strings.Contains(timeline, "kept his leg") ||
		strings.Index(timeline, "deep infection") < strings.Index(timeline, "What happened later") {
		t.Fatal("review confused the clinical decisions with another route or later findings")
	}
	act("reviewed", nil)
	completed := show("overlay", "Nora", "Eli", "Mina", "Dev", "Luis", "Tuesday, 8:15 a.m.", "Mina’s Wednesday message", "Read transcripts", "Reread review", "Start a new session")
	if strings.Contains(completed, `data-action="new"`) {
		t.Fatal("the visit can only be cleared from the confirmation dialog")
	}
	record := show("record", nora.Greeting, nora.Goodbye, eli.Greeting, eli.Diagnosis[1].Line, eli.Plan[1].Reply,
		mina.Greeting, mina.FollowUp[1].Reply, mina.Diagnosis[0].Line, mina.Plan[1].Line, "Wednesday · Voice message", mina.Diagnosis[0].Reply, mina.Plan[1].Reply,
		dev.Greeting, dev.Opening[2].Reply, dev.Diagnosis[0].Reply, dev.Plan[1].After, luis.Greeting, luis.Opening[1].Recall, call.Words,
		call.Responses[0].Reply, "Hospital update · Overnight", "amputated below the knee", call.Responses[0].Update.Last)
	if strings.Count(record, "<details>") != 5 || strings.Count(record, "Wednesday · Voice message") != 1 || strings.Contains(record, "<details open") {
		t.Fatal("expected one collapsed transcript per patient")
	}
	for _, hidden := range []string{nora.Plan[0].Reply, eli.Diagnosis[0].Line, eli.Plan[0].Reply, mina.FollowUp[0].Reply, mina.Diagnosis[1].Reply, mina.Plan[0].Reply,
		dev.Opening[0].Reply, dev.Opening[1].Reply, dev.Diagnosis[1].Reply, dev.Plan[0].After, luis.Plan[1].Reply,
		call.Responses[1].Line, call.Responses[1].Update.Last, luis.Plan[1].Update.Last, "He keeps his leg."} {
		if strings.Contains(record, hidden) {
			t.Fatalf("completed record leaked %q", hidden)
		}
	}
	show("restart", "Keep this shift", "Clear shift and start again")
	show("recovery", "Try again", "Start a new session")
}
