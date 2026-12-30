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
	game.Intro: "See patient", game.Opening: "Respond", game.FollowUp: "Respond",
	game.Intake: "Read intake", game.Diagnosis: "View AI suggestions",
	game.Goodbye: "Continue", game.Complete: "Close visit",
}

var moments = map[game.Step]string{
	game.Intro: "Consultation", game.Opening: "Choose your response",
	game.Chair: "Consultation", game.FollowUp: "Choose your response",
	game.Reply: "Consultation", game.Intake: "Patient intake",
	game.Diagnosis: "Explain your diagnosis", game.Plan: "Explain your plan",
	game.Outcome: "Treatment", game.Goodbye: "End of consultation",
}

// The consultation frame pairs the clinician's words with the immediate reply.
// Keep earlier lines in the transcript when the patient moves on.
func spoken(v *game.Visit) string {
	switch v.Step {
	case game.Chair, game.Reply, game.Outcome, game.Intake:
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
	"label":           func(action game.Step) string { return actionLabels[action] },
	"moment":          func(step game.Step) string { return moments[step] },
	"spoken":          spoken,
	"latest":          latest,
}).Parse(markup))

func HTML(name string, v *game.Shift) string {
	var out strings.Builder
	if err := screens.ExecuteTemplate(&out, name, v); err != nil {
		panic(err)
	}
	return out.String()
}

func Screen(step game.Step) string {
	switch step {
	case game.Desk, game.File, game.Complete:
		return "reception"
	case game.Intake, game.Diagnosis, game.Plan:
		return "portal"
	default:
		return "room"
	}
}

// Announcement summarizes just the new lines, including stage directions,
// without having a screen reader recite the transcript on each move.
func Announcement(v *game.Visit) string {
	p := v.Patient
	switch v.Step {
	case game.Desk:
		return p.Day + " " + p.Period + ". Open " + p.Name + "’s file."
	case game.File:
		return p.Name + ", " + p.Day + " at " + p.Appointment + " See patient."
	case game.Complete:
		return "Monday’s visits are complete. Both transcripts are available."
	case game.Intake:
		return p.Name + "’s chart. Read the intake and consultation notes."
	case game.Diagnosis:
		return "AI suggestions available. Explain your diagnosis."
	case game.Plan:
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
