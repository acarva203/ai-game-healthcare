//go:build js && wasm

package main

import (
	"bytes"
	"encoding/json"

	"secondopinion/game"
	"secondopinion/internal/results"
)

const (
	local   = "local"
	optedIn = "opted-in"
	sending = "sending"
	failed  = "failed"
	shared  = "shared"
)

type sharing struct {
	State   string
	Consent results.Consent
}

type session struct {
	Shift   json.RawMessage
	Sharing sharing
}

// Keep the decision and the visit history in one write. A failed save must
// never leave an older player's permission attached to a different shift.
func (a *app) saveSession() ([]byte, error) {
	data, err := a.shift.Save()
	if err != nil || a.sharing.State == "" {
		return data, err
	}
	return json.Marshal(session{data, a.sharing})
}

func (a *app) restoreSession(data []byte) (*game.Shift, error) {
	data = bytes.TrimSpace(data)
	var saved session
	if len(data) > 0 && data[0] == '{' {
		if err := json.Unmarshal(data, &saved); err != nil {
			return nil, err
		}
	} else {
		saved.Shift = data
	}
	s, err := game.RestoreShift(saved.Shift)
	if err != nil {
		return nil, err
	}
	// Old histories, unknown choices and mismatched destinations stay local.
	p := saved.Sharing
	a.sharing = sharing{State: local}
	switch {
	case bytes.Equal(data, []byte("[]")):
		// An empty desk after restart still needs a fresh choice.
		a.sharing = sharing{}
	case a.destination.Accepts(p.Consent):
		switch {
		case s.Step != game.Complete && p.State == optedIn, s.Step == game.Complete && p.State == shared:
			a.sharing = p
		case s.Step == game.Complete && (p.State == sending || p.State == failed || p.State == optedIn):
			// The tab closed before a receipt. Only an explicit retry may send.
			a.sharing = sharing{State: failed, Consent: p.Consent}
		}
	}
	return s, nil
}

func (a *app) chooseSharing(action string) {
	if a.sharing.State != "" || a.shift.Step != game.Desk {
		return
	}
	switch action {
	case "share":
		if !a.destination.Enabled() {
			return
		}
		a.sharing = sharing{State: optedIn, Consent: a.destination.OptIn()}
	case "local":
		a.sharing = sharing{State: local}
	default:
		return
	}
	a.render(true)
	a.save(false)
}

func (a *app) sendResults() {
	p := a.sharing
	if (p.State != optedIn && p.State != failed) || !a.destination.Accepts(p.Consent) {
		return
	}
	summary := a.shift.Results()
	if summary == nil {
		return
	}
	a.sharing.State = sending
	a.showSharing()
	a.save(false)
	go func() {
		err := a.destination.Submit(p.Consent, summary)
		if a.sharing.Consent != p.Consent || a.sharing.State != sending {
			return
		}
		a.sharing.State = shared
		if err != nil {
			a.sharing.State = failed
		}
		a.showSharing()
		a.save(false)
	}()
}

func (a *app) showSharing() {
	status := query("#result-message")
	if !status.Truthy() {
		return
	}
	retry := query(`[data-action="retry-share"]`)
	msg := "Results kept in this tab."
	switch a.sharing.State {
	case optedIn, sending:
		msg = "Sharing anonymous results…"
	case shared:
		msg = "Anonymous results shared."
	case failed:
		msg = "Sharing couldn’t be confirmed. Your review is ready."
	}
	status.Set("textContent", msg)
	retry.Set("hidden", a.sharing.State != failed)
	if document.Get("activeElement").Equal(retry) && a.sharing.State != failed {
		focus(query(".slip .next"))
	}
}

func (a *app) withdraw() {
	if a.panel != "pause" || a.sharing.State != optedIn {
		return
	}
	a.sharing = sharing{State: local}
	a.save(false)
	box := query("#share-preference")
	box.Call("querySelector", "[role=status]").Set("textContent", "Sharing is off. Results will stay in this tab.")
	box.Call("querySelector", "button").Set("hidden", true)
	focus(query(`#panel [autofocus]`))
}
