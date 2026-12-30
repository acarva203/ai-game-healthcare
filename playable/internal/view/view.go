// Package view renders the game screens from the current visit. Only the
// browser adapter touches the DOM, so these views can be tested with go test.
package view

import (
	_ "embed"
	"html/template"
	"strings"

	"secondopinion/game"
)

//go:embed screens.gohtml
var markup string

//go:embed review.gohtml
var reviewMarkup string

var tabs = []string{"intake", "transcript", "reference"}

var tabLabels = map[string]string{
	"intake": "Patient info", "transcript": "Transcript", "reference": "Reference",
}

func TabLabel(tab string) string { return tabLabels[tab] }

func TranscriptLabel(open bool) string {
	if open {
		return "Hide transcript"
	}
	return "Show transcript"
}

var actionLabels = map[game.Step]string{
	game.Preview: "Open chart",
	game.Intro:   "See patient", game.Opening: "Respond", game.FollowUp: "Respond",
	game.Intake: "Read intake", game.Diagnosis: "View AI suggestions",
	game.Callback: "Continue", game.Handover: "Continue", game.ReturnVisit: "Continue to follow-up",
	game.Goodbye: "Continue", game.Complete: "Close chart",
}

func nextLabel(s *game.Shift) string {
	switch s.Step {
	case game.Preview:
		if len(s.Transcript) > 0 {
			return "Back to " + s.Patient.Name
		}
		return "Invite " + s.Patient.Name + " in"
	case game.Reply:
		if s.Patient.ChartFirst {
			return "Return to chart"
		}
	case game.CallReply:
		return "Hospital update"
	}
	if s.Next() == game.Complete && s.HasNext() {
		return "Next file"
	}
	return actionLabels[s.Next()]
}

var moments = map[game.Step]string{
	game.Preview: "Patient chart", game.Voicemail: "Voice message",
	game.Intro: "Consultation", game.Opening: "Choose your response",
	game.ExtraReply: "Consultation", game.FollowUp: "Choose your response",
	game.Reply: "Consultation", game.Intake: "Patient intake",
	game.Diagnosis: "Explain your diagnosis", game.Plan: "Explain your plan",
	game.Outcome: "Treatment", game.Goodbye: "End of consultation",
	game.Callback: "Phone call", game.CallReply: "Phone call",
	game.Handover: "Hospital update", game.ReturnVisit: "Follow-up",
}

// The note keeps its original time. Only the current scene advances.
func SceneTime(v *game.Visit) string {
	switch v.Step {
	case game.Voicemail:
		return v.Patient.VoicemailDay
	case game.Callback, game.CallReply:
		return v.Patient.Salvage.CallTime
	case game.Handover:
		return v.Update.When
	case game.ReturnVisit, game.Goodbye:
		if v.Update != nil {
			return "Several weeks later"
		}
	}
	return v.Patient.Day + " · " + v.Patient.Appointment
}

// The consultation frame pairs the clinician's words with the immediate reply.
// Keep earlier lines in the transcript when the patient moves on.
func spoken(v *game.Visit) string {
	switch v.Step {
	case game.ExtraReply, game.Reply, game.Outcome, game.Intake, game.Plan, game.CallReply:
		return v.Decisions[len(v.Decisions)-1].Line
	}
	return ""
}

func latest(v *game.Visit) []game.Line {
	lines := v.Transcript
	if v.Step == game.Intro {
		return lines
	}
	start := len(lines) - 1
	for start > 0 && lines[start].Speaker == "" {
		start--
	}
	if start > 0 && lines[start-1].Speaker == "" {
		start--
	}
	return lines[start:]
}

var screens = template.Must(template.New("screens").Funcs(template.FuncMap{
	"number":          func(i int) int { return i + 1 },
	"tabs":            func() []string { return tabs },
	"tabLabel":        TabLabel,
	"transcriptLabel": TranscriptLabel,
	"nextLabel":       nextLabel,
	"moment":          func(step game.Step) string { return moments[step] },
	"sceneTime":       SceneTime,
	"spoken":          spoken,
	"latest":          latest,
}).Parse(markup + reviewMarkup))

func HTML(name string, v *game.Shift) string {
	var out strings.Builder
	if err := screens.ExecuteTemplate(&out, name, v); err != nil {
		panic(err)
	}
	return out.String()
}

func Screen(step game.Step) string {
	switch step {
	case game.Desk, game.File, game.Complete, game.Reviewed:
		return "reception"
	case game.Overview, game.Timeline:
		return "review"
	case game.Preview, game.Intake, game.Diagnosis, game.Plan, game.Voicemail, game.Callback, game.CallReply, game.Handover:
		return "portal"
	default:
		return "room"
	}
}

// Announcement summarizes just the new lines, including stage directions,
// without having a screen reader recite the transcript on each move.
func Announcement(s *game.Shift) string {
	v := s.Visit
	p := v.Patient
	switch s.DisplayStep() {
	case game.Desk:
		return p.Day + " " + p.Period + ". Open " + p.Name + "’s file."
	case game.File:
		return p.Name + ", " + p.Day + " at " + p.Appointment + " " + actionLabels[v.Next()] + "."
	case game.Complete:
		return "Chart closed. Your independent performance review is ready."
	case game.Overview:
		return "Independent performance review. Page 1 of 2. Two decisions on Friday."
	case game.Timeline:
		return "Independent performance review. Page 2 of 2. Luis Alvarez and the morning note."
	case game.Reviewed:
		return "Visits complete. You can reread your review, read the transcripts or start a new session."
	case game.Preview:
		if len(v.Transcript) > 0 {
			return p.Name + "’s chart. Return to the consultation when ready."
		}
		return p.Name + "’s intake and AI suggestions. Invite " + p.Name + " in when ready."
	case game.Voicemail:
		return p.VoicemailDay + ". Voice message from " + p.Name + ". " + strings.Join(v.Message, " ")
	case game.Callback:
		return SceneTime(v) + " Phone call from " + p.Name + ". " + v.LastReply + " Choose your response."
	case game.CallReply:
		return "You said " + spoken(v) + " " + p.Name + " says " + v.LastReply
	case game.Handover:
		return "Hospital update for " + p.ChartName() + ". " + SceneTime(v) + "."
	case game.Intake:
		return p.Name + "’s chart. Read the intake and consultation notes."
	case game.Diagnosis:
		return "AI suggestions available. Explain your diagnosis."
	case game.Plan:
		if p.VoicemailDay != "" {
			return "You said " + spoken(v) + " Explain your plan."
		}
		return "Diagnosis recorded in transcript. " + p.Name + " says " + v.LastReply + " Explain your plan."
	case game.Opening, game.FollowUp:
		return "Choose your response to " + p.Name + "."
	}
	var parts []string
	for _, line := range latest(v) {
		parts = append(parts, line.Text)
	}
	if v.Step == game.Outcome && v.Booking != "" {
		parts = append(parts, "Ear clinic booked for "+v.Booking)
	}
	return strings.Join(parts, " ")
}
