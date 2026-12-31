package results

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"secondopinion/game"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

var testDestination = Destination{"https://game.example", strings.Repeat("a", 64)}

func TestConsentBoundToOneProjectAndShift(t *testing.T) {
	d := testDestination
	c := d.OptIn()
	if !d.Accepts(c) || d.Accepts(Consent{}) || d.OptIn().ID == c.ID {
		t.Fatal("invalid or repeated consent")
	}
	other := d
	other.ID = strings.Repeat("b", 64)
	expired := c
	expired.Version++
	legacy := c
	legacy.Project = "https://abcdefghijklmnopqrst.supabase.co"
	if other.Accepts(c) || d.Accepts(expired) || d.Accepts(legacy) {
		t.Fatal("stale consent accepted")
	}
	for _, dest := range []Destination{{}, {d.Origin, "invalid"}, {"http://localhost", d.ID}, {d.Origin + "/extra", d.ID}} {
		if dest.Enabled() || dest.OptIn() != (Consent{}) {
			t.Fatal("invalid destination enabled")
		}
	}
	if d.Submit(c, nil) == nil || d.Submit(Consent{}, &game.Results{}) == nil {
		t.Fatal("missing permission or results accepted")
	}
}

func TestRequestAndReceipts(t *testing.T) {
	d := testDestination
	c := d.OptIn()
	orig := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = orig })
	s := &game.Results{Visits: map[string]game.VisitResult{"nora": {Opening: 3}}}
	for _, tc := range []struct {
		status int
		body   string
		ok     bool
	}{
		{200, `{"submission_id":"` + c.ID + `"}`, true}, {200, `{"submission_id":"other"}`, false},
		{200, "<html></html>", false}, {409, "", false}, {503, "", false},
	} {
		http.DefaultTransport = roundTrip(func(r *http.Request) (*http.Response, error) {
			if r.Method != "POST" || r.URL.String() != d.Origin+"/api/results" ||
				r.Header.Get("X-Results-Destination") != d.ID || r.Header.Get("Content-Type") != "application/json" ||
				r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
				t.Error("invalid request")
			}
			var obj map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
				t.Fatal(err)
			}
			if len(obj) != 5 || string(obj["submission_id"]) != `"`+c.ID+`"` || string(obj["consent_version"]) != "1" || obj["habit"] == nil || obj["outcome"] == nil || obj["visits"] == nil {
				t.Fatalf("unexpected payload %s", obj)
			}
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		if err := d.Submit(c, s); (err == nil) != tc.ok {
			t.Errorf("HTTP %d: %v", tc.status, err)
		}
	}
}
