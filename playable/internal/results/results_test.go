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

var testDestination = Destination{"https://abcdefghijklmnopqrst.supabase.co", "sb_publishable_example"}

func TestConsentBoundToOneProjectAndShift(t *testing.T) {
	d := testDestination
	c := d.OptIn()
	if !d.Accepts(c) || d.Accepts(Consent{}) || d.OptIn().ID == c.ID {
		t.Fatal("invalid or repeated consent")
	}
	other := d
	other.URL = "https://tsrqponmlkjihgfedcba.supabase.co"
	expired := c
	expired.Version++
	if other.Accepts(c) || d.Accepts(expired) {
		t.Fatal("stale consent accepted")
	}
	for _, dest := range []Destination{{}, {d.URL, "sb_secret_example"}, {"http://localhost", d.Key}, {d.URL + ".invalid", d.Key}} {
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
		{201, "", true}, {409, `{"code":"23505"}`, true}, {409, `{"code":"23503"}`, false}, {401, "", false}, {200, "<html></html>", false}, {503, "", false},
	} {
		http.DefaultTransport = roundTrip(func(r *http.Request) (*http.Response, error) {
			if r.Method != "POST" || r.URL.String() != d.URL+"/rest/v1/second_opinion_results" ||
				r.Header.Get("apikey") != d.Key || r.Header.Get("Prefer") != "return=minimal" ||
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
