//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"
	"time"

	"secondopinion/game"
)

// Read Nora-only saves until this tab has written its first shift record.
const legacyKey = "second-opinion:nora:1"
const saveKey = "second-opinion:shift:1"
const placeKey = saveKey + ":place"
const optionsKey = "second-opinion:preferences"

type bookmark struct {
	Patient             string
	Step                game.Step
	Sources             map[string]float64
	Note, History, Page float64
	Message             float64
	OpenDetails         []bool `json:"CallDetails"` // retain existing phone bookmarks
	Anchor              string
	Offset              float64
	Paused              bool
}

// Reflect.get lets Go recover even if accessing sessionStorage itself throws
// (some browsers deny it on local files). Never report success on a failed write.
func withStorage(fn func(js.Value)) bool {
	defer func() {
		if err := recover(); err != nil {
			if _, ok := err.(js.Error); !ok {
				panic(err)
			}
		}
	}()
	storage := window.Get("Reflect").Call("get", window, "sessionStorage")
	if !storage.Truthy() {
		return false
	}
	fn(storage)
	return true
}

func (a *app) start() {
	var record, place, preferences js.Value
	available := withStorage(func(s js.Value) {
		record = s.Call("getItem", saveKey)
		if record.IsNull() || record.IsUndefined() {
			record = s.Call("getItem", legacyKey)
		}
		place = s.Call("getItem", placeKey)
		preferences = s.Call("getItem", optionsKey)
	})
	query("#storage-note").Set("hidden", available)
	var err error
	shift := game.NewShift()
	if record.Type() == js.TypeString {
		shift, err = a.restoreSession([]byte(record.String()))
	}
	if err != nil || (!available && a.panel == "recovery") {
		if a.panel == "recovery" {
			query("#retry-error").Set("textContent", "Still unable to open this visit. Your record is unchanged.")
		} else {
			a.openPanel("recovery", js.Undefined())
		}
		return
	}
	if a.panel != "" {
		a.closePanel()
	}
	a.shift = shift
	if preferences.Truthy() {
		var options struct{ Size, Motion string }
		if json.Unmarshal([]byte(preferences.String()), &options) == nil {
			style := document.Get("documentElement").Get("dataset")
			if options.Size == "large" || options.Size == "larger" {
				style.Set("size", options.Size)
			}
			if options.Motion == "on" || options.Motion == "off" {
				style.Set("motion", options.Motion)
			}
		}
	}
	var pos bookmark
	resume := place.Truthy() && json.Unmarshal([]byte(place.String()), &pos) == nil && pos.Step == shift.DisplayStep() && pos.Patient == shift.Patient.ID
	if resume {
		a.reading = pos
	}
	a.showTitle(false)
}

func (a *app) showTitle(moveFocus bool) {
	a.atTitle = true
	document.Set("title", "Second Opinion")
	for _, id := range []string{"reception", "room", "portal", "review"} {
		query("#"+id).Set("hidden", true)
	}
	query("#landing").Set("hidden", false)
	query(".continue-game").Set("disabled", a.sharing.State == "")
	query("#announcement").Set("textContent", "Second Opinion main menu.")
	window.Call("scrollTo", 0, 0)
	if moveFocus {
		focus(query(".start-game"))
	}
}

func (a *app) enterShift() {
	a.atTitle = false
	a.render(true)
	if a.reading.Step != "" {
		a.restorePlace()
		if a.reading.Paused && query(".pause").Truthy() {
			a.openPanel("pause", query(".pause"))
		}
	}
}

func (a *app) rememberChart() {
	if a.reading.Sources == nil {
		a.reading.Sources = make(map[string]float64)
	}
	a.reading.Sources[a.shift.Tab] = query("#evidence").Get("scrollTop").Float()
	a.reading.Note = query("#note").Get("scrollTop").Float()
	a.reading.Step = a.shift.Step
}

// A modal can resize the page or scroll its opener into view. Record the
// underlying position before opening it, including while reloading paused.
func (a *app) rememberPlace() {
	a.reading.Patient = a.shift.Patient.ID
	a.reading.OpenDetails = nil
	if content := query(".call, .report"); content.Truthy() {
		details := content.Call("querySelectorAll", "details")
		for i := 0; i < details.Length(); i++ {
			a.reading.OpenDetails = append(a.reading.OpenDetails, details.Index(i).Get("open").Bool())
		}
	}
	if query("#evidence").Truthy() {
		a.rememberChart()
	}
	if history := query(".history"); history.Truthy() {
		a.reading.History = history.Get("scrollTop").Float()
	}
	if message := query(".message"); message.Truthy() {
		a.reading.Message = message.Get("scrollTop").Float()
	}
	a.reading.Step = a.shift.DisplayStep()
	a.reading.Page = window.Get("scrollY").Float()
	a.reading.Anchor = ""
	if jumps := query(".jumps"); jumps.Truthy() && jumps.Get("offsetHeight").Int() > 0 {
		// Preserve the current section if the player changes font size.
		sections := []string{"decision", "note", "sources"}
		switch a.shift.Step {
		case game.Preview:
			sections = []string{"decision", "evidence", "note"}
		case game.Callback, game.CallReply:
			sections = []string{"decision", "note", "evidence"}
		}
		for _, id := range sections {
			offset := query(".chart-header").Get("offsetHeight").Float() - query("#"+id).Call("getBoundingClientRect").Get("top").Float()
			if offset >= -1 {
				a.reading.Anchor, a.reading.Offset = id, offset
				break
			}
		}
	}
}

func (a *app) restorePlace() {
	pos := a.reading
	// Reopen the optional records before measuring the scroll anchors.
	if content := query(".call, .report"); content.Truthy() {
		details := content.Call("querySelectorAll", "details")
		for i := 0; i < min(len(pos.OpenDetails), details.Length()); i++ {
			details.Index(i).Set("open", pos.OpenDetails[i])
		}
	}
	if history := query(".history"); history.Truthy() {
		history.Set("scrollTop", pos.History)
	}
	if message := query(".message"); message.Truthy() {
		message.Set("scrollTop", pos.Message)
	}
	y := pos.Page
	if query("#evidence").Truthy() {
		query("#evidence").Set("scrollTop", pos.Sources[a.shift.Tab])
		query("#note").Set("scrollTop", pos.Note)
		switch pos.Anchor {
		case "decision", "note", "sources", "evidence":
			y = sectionTop(query("#"+pos.Anchor)) + pos.Offset
		}
	}
	window.Call("scrollTo", 0, y)
}

func (a *app) bookmark() {
	if a.atTitle || !query("#storage-note").Get("hidden").Bool() || a.panel == "recovery" || a.panel == "restart" {
		return
	}
	a.reading.Paused = a.panel == "pause"
	if !a.reading.Paused {
		a.rememberPlace()
	}
	if data, err := json.Marshal(a.reading); err == nil {
		withStorage(func(s js.Value) { s.Call("setItem", placeKey, string(data)) })
	}
}

func (a *app) savePreferences() {
	style := document.Get("documentElement").Get("dataset")
	data, _ := json.Marshal(map[string]string{"Size": style.Get("size").String(), "Motion": style.Get("motion").String()})
	withStorage(func(s js.Value) { s.Call("setItem", optionsKey, string(data)) })
}

func (a *app) save(feedback bool) {
	data, err := a.saveSession()
	ok := err == nil && withStorage(func(s js.Value) {
		s.Call("removeItem", placeKey)
		s.Call("setItem", saveKey, string(data))
	})
	query("#storage-note").Set("hidden", ok)
	if !ok {
		query("#saved").Set("textContent", "")
		if label := query(".save-status"); label.Truthy() {
			label.Set("textContent", "")
		}
		return
	}
	if !feedback {
		return
	}
	if a.statusTimer != nil {
		a.statusTimer.Stop()
	}
	label := query(".save-status")
	announce := query("#saved")
	const message = "Saved in this tab"
	if label.Truthy() {
		label.Set("textContent", message)
	}
	// Only the first success needs an audible announcement.
	if announce.Get("textContent").String() == "" {
		announce.Set("textContent", message)
	}
	a.statusTimer = time.AfterFunc(2300*time.Millisecond, func() {
		if label.Truthy() {
			label.Set("textContent", "")
		}
	})
}
