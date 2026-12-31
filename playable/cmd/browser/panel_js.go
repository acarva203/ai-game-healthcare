//go:build js && wasm

package main

import (
	"syscall/js"
	"time"

	"secondopinion/game"
	"secondopinion/internal/view"
)

// The browser makes the rest of the game inert for a modal. Keep the modal
// separate from the game templates so closing it never redraws the scene.
func (a *app) openPanel(name string, opener js.Value) {
	panel := query("#panel")
	if a.panel == "" {
		a.returnFocus = opener
	}
	if name == "pause" {
		a.rememberPlace()
	}
	a.panel = name
	panel.Set("innerHTML", view.HTML(name, a.shift))
	if name == "pause" {
		query("#share-preference").Set("hidden", a.sharing.State != optedIn)
	}
	if name == "pause" || name == "settings" {
		fields := panel.Call("querySelectorAll", "input")
		for i := 0; i < fields.Length(); i++ {
			f := fields.Index(i)
			value := document.Get("documentElement").Get("dataset").Get(f.Get("name").String())
			f.Set("checked", f.Get("value").Equal(value))
		}
	}
	if !panel.Get("open").Bool() {
		panel.Call("showModal")
	}
	panel.Set("scrollTop", 0)
	focus(panel.Call("querySelector", "[autofocus]"))
}

func (a *app) closePanel() {
	panel := query("#panel")
	resume := a.panel == "pause"
	panel.Call("close")
	panel.Call("replaceChildren")
	a.panel = ""
	if a.returnFocus.Truthy() && a.returnFocus.Get("isConnected").Bool() {
		focus(a.returnFocus)
	}
	if resume {
		a.restorePlace()
	}
}

func (a *app) panelAction(action string) {
	switch action {
	case "withdraw":
		a.withdraw()
	case "menu":
		if a.panel == "pause" {
			a.closePanel()
			a.bookmark()
			a.showTitle(true)
		}
	case "dismiss":
		switch {
		case a.panel == "recovery":
			// Don't let Escape overwrite an unreadable record with the desk.
			return
		case a.panel == "restart" && !a.atTitle && a.shift.Step != game.Complete:
			a.openPanel("recovery", js.Undefined())
		default:
			a.closePanel()
		}
	case "restart":
		if a.panel == "recovery" {
			a.openPanel("restart", js.Undefined())
		}
	case "retry":
		if a.panel == "recovery" {
			a.start()
		}
	case "new":
		if a.panel != "restart" {
			return
		}
		if a.shift.Step == game.Complete && !a.atTitle {
			if !a.shift.Apply(game.Event{Action: "new", Time: time.Now().UnixMilli()}) {
				return
			}
		} else {
			a.shift = game.NewShift()
		}
		a.closePanel()
		a.reading = bookmark{}
		a.sharing = sharing{}
		query("#saved").Set("textContent", "")
		a.enterShift()
		a.save(false)
	}
}

func (a *app) preference(event js.Value) {
	field := event.Get("target")
	if (a.panel == "pause" || a.panel == "settings") && field.Get("checked").Truthy() {
		document.Get("documentElement").Get("dataset").Set(field.Get("name").String(), field.Get("value").String())
		a.savePreferences()
	}
}

func trapTab(event, container js.Value) {
	if event.Get("key").String() != "Tab" {
		return
	}
	controls := container.Call("querySelectorAll", "button, input:checked, summary, details[open] [tabindex='0']")
	first, last := controls.Index(0), controls.Index(controls.Length()-1)
	active := document.Get("activeElement")
	back := event.Get("shiftKey").Bool()
	if back && (active.Equal(first) || active.Equal(container)) {
		event.Call("preventDefault")
		last.Call("focus")
	} else if !back && active.Equal(last) {
		event.Call("preventDefault")
		first.Call("focus")
	}
}
