//go:build js && wasm

package main

import (
	"strings"
	"syscall/js"
	"testing"
	"time"

	"secondopinion/game"
)

func TestTapAfterKeyboard(t *testing.T) {
	testSession(t)
	first := tap{120, 400, time.Now()}
	next := tap{124, 399, first.at.Add(120 * time.Millisecond)}
	if !next.repeats(first) || (tap{120, 520, next.at}).repeats(first) ||
		(tap{120, 400, first.at.Add(time.Second)}).repeats(first) {
		t.Fatal("only quick taps near the previous point should be ignored")
	}
	a := app{lastTap: first, panel: "pause"}
	a.keydown(js.ValueOf(map[string]any{
		"key": "1", "altKey": false, "ctrlKey": false, "metaKey": false, "repeat": false,
	}))
	if next.repeats(a.lastTap) {
		t.Fatal("a key press should break the double tap sequence")
	}
}

// Run under go_js_wasm_exec. Use an isolated Map, never a player's storage.
func testSession(t *testing.T) js.Value {
	t.Helper()
	oldWindow, oldDocument := window, document
	t.Cleanup(func() { window, document = oldWindow, oldDocument })
	storage := js.Global().Get("Map").New()
	storage.Set("getItem", storage.Get("get"))
	storage.Set("setItem", storage.Get("set"))
	storage.Set("removeItem", storage.Get("delete"))
	window = js.ValueOf(map[string]any{"sessionStorage": storage, "Reflect": js.Global().Get("Reflect")})
	nodes := js.Global().Get("Map").New()
	for _, id := range []string{"#saved", ".save-status", "#storage-note", "#retry-error"} {
		nodes.Call("set", id, map[string]any{"textContent": ""})
	}
	nodes.Set("querySelector", nodes.Get("get"))
	document = nodes
	return storage
}

func TestSaveFailureAndRetry(t *testing.T) {
	storage := testSession(t)
	a := app{shift: game.NewShift()}
	a.shift.Apply(game.Event{Action: "file", Time: 1})
	a.save(false)
	previous := storage.Call("getItem", saveKey).String()
	a.shift.Apply(game.Event{Action: "intro", Time: 2})
	// Calling Map.set with an invalid receiver throws a JS exception, just
	// as a quota failure would. The original record must stay readable.
	storage.Set("setItem", storage.Get("set").Call("bind", js.Null()))
	a.save(true)
	if query("#storage-note").Get("hidden").Bool() || query("#saved").Get("textContent").String() != "" {
		t.Fatal("failed save reported success")
	}
	if storage.Call("getItem", saveKey).String() != previous || a.shift.Step != game.Intro {
		t.Fatal("save failure changed the live visit or its last good record")
	}
	storage.Set("setItem", storage.Get("set"))
	a.save(true)
	defer a.statusTimer.Stop()
	if !query("#storage-note").Get("hidden").Bool() || query(".save-status").Get("textContent").String() != "Saved in this tab" {
		t.Fatal("successful retry was not acknowledged")
	}
	v, err := game.RestoreShift([]byte(storage.Call("getItem", saveKey).String()))
	if err != nil || v.Step != game.Intro || len(v.Transcript) != 2 {
		t.Fatalf("retry failed to preserve a single greeting: %v", err)
	}
}

func TestRecoveryDoesNotOverwrite(t *testing.T) {
	storage := testSession(t)
	const bad = "incomplete record"
	storage.Call("setItem", saveKey, bad)
	a := app{shift: game.NewShift(), panel: "recovery"}
	a.panelAction("dismiss")
	a.panelAction("retry")
	a.bookmark()
	if a.panel != "recovery" || !strings.Contains(query("#retry-error").Get("textContent").String(), "unchanged") || storage.Call("getItem", saveKey).String() != bad {
		t.Fatal("a retry must not discard or partially apply an invalid record")
	}
	window.Set("sessionStorage", js.Null())
	if withStorage(func(js.Value) { t.Fatal("called storage handler with no storage") }) {
		t.Fatal("unavailable storage reported success")
	}
}
