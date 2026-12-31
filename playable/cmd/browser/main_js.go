//go:build js && wasm

// Command browser connects the Go game to the original storyboard layout.
package main

import (
	"strconv"
	"syscall/js"
	"time"

	"secondopinion/game"
	"secondopinion/internal/results"
	"secondopinion/internal/view"
)

var (
	window   = js.Global()
	document = window.Get("document")
)

type app struct {
	shift       *game.Shift
	destination results.Destination
	sharing     sharing
	lastTap     tap
	atTitle     bool
	panel       string
	returnFocus js.Value
	reading     bookmark
	statusTimer *time.Timer
}

type tap struct {
	x, y int
	at   time.Time
}

func (p tap) repeats(previous tap) bool {
	dx, dy := p.x-previous.x, p.y-previous.y
	return p.at.Sub(previous.at) < 320*time.Millisecond && dx*dx+dy*dy < 24*24
}

func readingAction(action string) bool {
	switch action {
	case "why", "source", "tab", "transcript":
		return true
	}
	return false
}

func query(selector string) js.Value { return document.Call("querySelector", selector) }

func on(target js.Value, name string, handler func(js.Value)) {
	// These handlers stay registered for the lifetime of the page.
	target.Call("addEventListener", name, js.FuncOf(func(_ js.Value, args []js.Value) any {
		handler(args[0])
		return nil
	}))
}

func (a *app) click(event js.Value) {
	button := event.Get("target").Call("closest", "button[data-action]")
	if !button.Truthy() {
		return
	}
	// A second click can land on a newly rendered line at the same spot.
	// Allow fast deliberate clicks elsewhere, and don't debounce keyboard use
	// or a reader opening and closing the same explanation.
	if event.Get("detail").Int() > 0 {
		point := tap{event.Get("clientX").Int(), event.Get("clientY").Int(), time.Now()}
		action := button.Get("dataset").Get("action").String()
		if !readingAction(action) && action != "jump" && point.repeats(a.lastTap) {
			return
		}
		a.lastTap = point
	} else {
		a.lastTap = tap{}
	}
	a.activate(button)
}

func (a *app) activate(button js.Value) {
	if !button.Truthy() || button.Call("closest", "[hidden], [inert]").Truthy() {
		return
	}
	data := button.Get("dataset")
	now := time.Now()
	e := game.Event{Action: data.Get("action").String(), Time: now.UnixMilli()}
	if a.panel != "" {
		if button.Call("closest", "#panel").Truthy() {
			a.panelAction(e.Action)
		}
		return
	}
	if a.atTitle && e.Action != "save" {
		switch e.Action {
		case "start":
			if a.sharing.State != "" {
				a.openPanel("restart", button)
			} else {
				a.enterShift()
			}
		case "continue":
			if a.sharing.State != "" {
				a.enterShift()
			}
		case "settings", "exit":
			a.openPanel(e.Action, button)
		}
		return
	}
	if a.sharing.State == "" && e.Action != "save" {
		a.chooseSharing(e.Action)
		return
	}
	switch e.Action {
	case "retry-share":
		if a.sharing.State == failed {
			a.sendResults()
		}
		return
	case "pause", "record", "restart":
		a.openPanel(e.Action, button)
		return
	case "jump":
		jumpTo(query("#" + button.Call("getAttribute", "aria-controls").String()))
		return
	case "save":
		a.save(true)
		return
	}
	reading := readingAction(e.Action)
	switch e.Action {
	case "choose", "why":
		i, err := strconv.Atoi(data.Get("index").String())
		if err != nil {
			return
		}
		e.Value = i
	case "tab":
		e.Value = data.Get("tab").String()
	}
	if (e.Action == "tab" || !reading) && query("#evidence").Truthy() {
		a.rememberChart()
	}
	before := a.shift.Visit
	if !a.shift.Apply(e) {
		return
	}
	if before != a.shift.Visit || (!reading && a.shift.Step == game.Callback) {
		a.reading = bookmark{}
	}
	if reading {
		a.updateReading(button, e)
	} else {
		a.render(true)
	}
	if e.Action == "complete" && a.shift.Step == game.Complete && a.sharing.State == optedIn {
		a.sendResults()
	} else {
		a.save(e.Action == "choose")
	}
}

func (a *app) keydown(event js.Value) {
	if event.Get("altKey").Bool() || event.Get("ctrlKey").Bool() || event.Get("metaKey").Bool() {
		return
	}
	key := event.Get("key").String()
	if event.Get("repeat").Bool() {
		switch key {
		case "Enter", " ", "1", "2", "3", "Escape":
			event.Call("preventDefault")
		}
		return
	}
	// A keyboard action between two taps starts a new interaction.
	a.lastTap = tap{}
	if a.panel != "" {
		trapTab(event, query("#panel"))
		return // the native modal handles Escape and its own controls
	}
	if key == "Tab" && a.shift.Step == game.File {
		trapTab(event, query(".slip"))
		return
	}
	var selector string
	switch key {
	case "Escape":
		if a.shift.Step == game.File {
			selector = ".close"
		} else if query(".pause").Truthy() {
			event.Call("preventDefault")
			a.openPanel("pause", document.Get("activeElement"))
		}
	case "1", "2", "3":
		selector = `[data-action="choose"][data-index="` + strconv.Itoa(int(key[0]-'1')) + `"]`
	case "Enter":
		if event.Get("target").Call("closest", "#review, button, a, summary, [tabindex='0']").Truthy() {
			return // keep native keyboard activation for focused controls
		}
		selector = ".next, .read-intake"
	default:
		return
	}
	if selector == "" {
		return
	}
	button := query(".screen:not([hidden])").Call("querySelector", selector)
	if button.Truthy() {
		event.Call("preventDefault")
		a.activate(button)
	}
}

func main() {
	config := query("#results-config").Get("dataset")
	a := &app{shift: game.NewShift(), destination: results.Destination{
		Origin: window.Get("location").Get("origin").String(), ID: config.Get("destinationId").String(),
	}}
	window.Get("history").Set("scrollRestoration", "manual")
	root := query("#game")
	on(root, "pointermove", func(event js.Value) {
		if event.Get("pointerType").String() == "mouse" {
			root.Get("classList").Call("add", "pointing")
		}
	})
	on(document, "click", a.click)
	on(document, "keydown", a.keydown)
	on(query("#panel"), "cancel", func(event js.Value) {
		event.Call("preventDefault")
		a.panelAction("dismiss")
	})
	on(query("#panel"), "change", a.preference)
	on(window, "pagehide", func(js.Value) { a.bookmark() })
	a.start()
	query("#loading").Set("hidden", true)
	select {}
}

// Update only the requested pane so reading never loses the other pane's
// scroll position, moves focus or commits a response.
func (a *app) updateReading(button js.Value, e game.Event) {
	v := a.shift
	if e.Action == "transcript" {
		button.Call("setAttribute", "aria-expanded", v.TranscriptOpen)
		button.Set("textContent", view.TranscriptLabel(v.TranscriptOpen))
		history := query("#history")
		history.Set("hidden", !v.TranscriptOpen)
		if excerpt := query("#excerpt"); excerpt.Truthy() {
			excerpt.Set("hidden", v.TranscriptOpen)
		}
		if v.TranscriptOpen && view.Screen(v.Step) == "room" {
			history.Set("scrollTop", history.Get("scrollHeight"))
		}
		return
	}
	if e.Action == "tab" {
		buttons := document.Call("querySelectorAll", "[data-tab]")
		for i := 0; i < buttons.Length(); i++ {
			tab := buttons.Index(i)
			tab.Call("setAttribute", "aria-pressed", tab.Equal(button))
		}
		left := query("#evidence")
		left.Set("innerHTML", view.HTML("evidence", v))
		left.Call("setAttribute", "aria-label", view.TabLabel(v.Tab))
		left.Set("scrollTop", a.reading.Sources[v.Tab])
		query("#announcement").Set("textContent", view.TabLabel(v.Tab))
		return
	}
	open := v.SourceOpen
	if e.Action == "why" {
		open = v.Expanded[e.Value.(int)]
	}
	button.Call("setAttribute", "aria-expanded", open)
	reason := query("#" + button.Call("getAttribute", "aria-controls").String())
	reason.Set("hidden", !open)
	if open {
		scrollIntoView(reason, "nearest")
		query("#announcement").Set("textContent", reason.Get("textContent"))
	}
}

func scrollIntoView(el js.Value, block string) {
	el.Call("scrollIntoView", map[string]any{"block": block})
}

func focus(el js.Value) {
	el.Call("focus", map[string]any{"preventScroll": true})
}

// The compact header can wrap at large text sizes. Use its rendered height.
func jumpTo(el js.Value) {
	focus(el)
	window.Call("scrollTo", 0, sectionTop(el))
}

func sectionTop(el js.Value) float64 {
	y := window.Get("scrollY").Float() + el.Call("getBoundingClientRect").Get("top").Float()
	return y - query(".chart-header").Get("offsetHeight").Float()
}

func (a *app) chart(portal js.Value) {
	v := a.shift
	switch v.Step {
	case game.Voicemail:
		portal.Call("setAttribute", "aria-label", "Voice message")
		portal.Set("innerHTML", view.HTML("voicemail", v))
		return
	case game.Callback, game.CallReply:
		portal.Call("setAttribute", "aria-label", "Phone call")
		portal.Set("innerHTML", view.HTML("call", v))
		return
	case game.Handover:
		portal.Call("setAttribute", "aria-label", "Hospital update")
		portal.Set("innerHTML", view.HTML("handover", v))
		return
	}
	portal.Call("setAttribute", "aria-label", "Patient chart")
	portal.Set("innerHTML", view.HTML("chart", v))
	query(".left").Set("scrollTop", a.reading.Sources[v.Tab])
	if v.Step == a.reading.Step || v.Step == game.Plan && a.reading.Step == game.Diagnosis {
		query(".right").Set("scrollTop", a.reading.Note)
	}
}

func (a *app) render(moveFocus bool) {
	v := a.shift
	step := v.DisplayStep()
	name := view.Screen(step)
	title := v.Patient.Day + " " + v.Patient.Period
	switch step {
	case game.Voicemail:
		title = v.Patient.VoicemailDay + " · Voice message from " + v.Patient.Name
	case game.Callback, game.CallReply, game.Handover, game.ReturnVisit, game.Goodbye:
		title = view.SceneTime(v.Visit) + " · " + v.Patient.Name
	case game.Complete:
		title = "Chart closed"
	case game.Overview:
		title = "Independent performance review · 1 of 2"
	case game.Timeline:
		title = "Independent performance review · 2 of 2"
	case game.Reviewed:
		title = "Visits complete"
	}
	consent := a.sharing.State == ""
	if consent {
		title = "Before your shift"
	}
	document.Set("title", "Second Opinion · "+title)
	// Keep the illustrated scenes loaded. Clear the controls on the
	// previous screen so they cannot receive focus or trigger an old action.
	query("#game").Get("classList").Call("remove", "pointing")
	for _, id := range []string{"landing", "reception", "room", "portal", "review"} {
		query("#"+id).Set("hidden", id != name)
	}
	screen := query("#" + name)
	for _, id := range []string{"tray", "overlay", "conversation", "dialogue"} {
		query("#" + id).Call("replaceChildren")
	}
	if name != "portal" {
		query("#portal").Call("replaceChildren")
	}
	if name != "review" {
		query("#review").Call("replaceChildren")
	}
	switch name {
	case "review":
		screen.Set("innerHTML", view.HTML("review", v))
	case "reception":
		desk := v.Step == game.Desk && !consent
		query("#tray").Set("hidden", !desk)
		query("#overlay").Set("hidden", desk)
		if consent {
			query("#overlay").Set("innerHTML", view.HTML("consent", v))
			enabled := a.destination.Enabled()
			query("#sharing-info").Set("hidden", !enabled)
			query("#sharing-unavailable").Set("hidden", enabled)
			query(`[data-action="share"]`).Set("hidden", !enabled)
		} else if desk {
			query("#tray").Set("innerHTML", view.HTML("tray", v))
		} else {
			query("#overlay").Set("innerHTML", view.HTML("overlay", v))
			a.showSharing()
		}
	case "room":
		screen.Call("setAttribute", "aria-label", "Consultation with "+v.Patient.Name)
		screen.Get("dataset").Set("patient", v.Patient.ID)
		screen.Get("classList").Call("toggle", "speaking", len(v.Available()) == 0)
		query("#conversation").Set("innerHTML", view.HTML("conversation", v))
		history := query(".history")
		if v.TranscriptOpen {
			history.Set("scrollTop", history.Get("scrollHeight"))
		}
		query("#dialogue").Set("innerHTML", view.HTML("dialogue", v))
	case "portal":
		a.chart(screen)
	}
	window.Call("scrollTo", 0, 0)
	screen.Set("scrollTop", 0)
	if moveFocus {
		// Move focus to the group, never to a suggested response.
		target := screen.Call("querySelector", ".decision, #dialogue, .slip, .read-intake, .message, .report h1")
		if v.Step == game.Intake || v.Step == game.Callback {
			target = query("#evidence")
		} else if v.Step == game.Preview {
			target = query("#note")
		}
		if !target.Truthy() {
			target = screen
		}
		if target.Get("tabIndex").Int() < 0 {
			target.Set("tabIndex", -1)
		}
		focus(target)
	}
	if jumps := query(".jumps"); jumps.Truthy() && jumps.Get("offsetHeight").Int() > 0 {
		switch v.Step {
		case game.Diagnosis:
			jumpTo(query("#note"))
		case game.Plan, game.CallReply:
			jumpTo(query("#decision"))
		}
	}
	if consent {
		query("#announcement").Set("textContent", "Choose whether to share results before your shift.")
	} else {
		query("#announcement").Set("textContent", view.Announcement(v))
	}
}
