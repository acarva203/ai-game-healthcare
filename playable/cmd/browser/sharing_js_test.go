//go:build js && wasm

package main

import (
	"testing"

	"secondopinion/game"
	"secondopinion/internal/results"
)

func TestConsentRestoreAndLegacyPrivacy(t *testing.T) {
	dest := results.Destination{URL: "https://abcdefghijklmnopqrst.supabase.co", Key: "sb_publishable_example"}
	a := app{destination: dest, shift: game.NewShift()}
	if _, err := a.restoreSession([]byte("[]")); err != nil || a.sharing.State != "" {
		t.Fatal("new shift skipped consent")
	}
	a.shift.Apply(game.Event{Action: "file", Time: 1})
	raw, _ := a.shift.Save()
	s, err := a.restoreSession(raw)
	if err != nil || s.Step != game.File || a.sharing.State != local {
		t.Fatal("old save was not local")
	}
	a.sharing = sharing{State: optedIn, Consent: dest.OptIn()}
	data, _ := a.saveSession()
	resume := app{destination: dest}
	if _, err = resume.restoreSession(data); err != nil || resume.sharing != a.sharing {
		t.Fatal("lost per-shift choice")
	}
	resume.destination = results.Destination{}
	if _, err = resume.restoreSession(data); err != nil || resume.sharing != (sharing{State: local}) {
		t.Fatal("sharing changed destination")
	}
	a.sharing = sharing{State: local}
	data, _ = a.saveSession()
	resume.destination = dest
	if _, err = resume.restoreSession(data); err != nil || resume.sharing != a.sharing {
		t.Fatal("withdrawal lost")
	}
}

func TestUploadStateOnReload(t *testing.T) {
	d := results.Destination{URL: "https://abcdefghijklmnopqrst.supabase.co", Key: "sb_publishable_example"}
	a := app{destination: d, shift: game.NewShift()}
	for a.shift.Step != game.Complete {
		e := game.Event{Time: 1, Action: string(a.shift.Next())}
		if len(a.shift.Available()) > 0 {
			e.Action = "choose"
			e.Value = 0
		}
		if !a.shift.Apply(e) {
			t.Fatalf("invalid action %v", e)
		}
	}
	for state, want := range map[string]string{sending: failed, failed: failed, shared: shared, optedIn: failed, local: local} {
		a.sharing = sharing{State: state, Consent: d.OptIn()}
		raw, _ := a.saveSession()
		b := app{destination: d}
		s, err := b.restoreSession(raw)
		if err != nil || s.Step != game.Complete || b.sharing.State != want {
			t.Fatalf("restoring %s: %v %+v", state, err, b.sharing)
		}
		if state != local && a.sharing.Consent != b.sharing.Consent {
			t.Fatal("retry must reuse the original receipt ID")
		}
		if state == local && b.sharing.Consent != (results.Consent{}) {
			t.Fatal("declined run retained an identifier")
		}
	}
}
