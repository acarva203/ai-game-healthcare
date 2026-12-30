// Package results sends a single, consented summary to the Supabase Data API.
// All gameplay, progress and review generation work without this package.
package results

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"runtime"
	"time"

	"secondopinion/game"
)

const Version = 1

var (
	projectURL  = regexp.MustCompile(`^https://[a-z0-9]{20}\.supabase\.co$`)
	publishable = regexp.MustCompile(`^sb_publishable_[a-zA-Z0-9_-]+$`)
	uuid        = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
)

type Destination struct {
	URL, Key string
}

func (d Destination) Enabled() bool {
	return projectURL.MatchString(d.URL) && publishable.MatchString(d.Key)
}

type Consent struct {
	Project string
	ID      string
	Version int
}

func (d Destination) OptIn() Consent {
	if !d.Enabled() {
		return Consent{}
	}
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return Consent{Project: d.URL, ID: fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), Version: Version}
}

func (d Destination) Accepts(c Consent) bool {
	return d.Enabled() && c.Project == d.URL && c.Version == Version && uuid.MatchString(c.ID)
}

// The primary key makes an explicit retry safe even when the first receipt
// was lost. A key is scoped to one shift and never reused for a new player.
func (d Destination) Submit(c Consent, summary *game.Results) error {
	if !d.Accepts(c) || summary == nil {
		return fmt.Errorf("missing consent or completed shift")
	}
	data, err := json.Marshal(struct {
		SubmissionID   string `json:"submission_id"`
		ConsentVersion int    `json:"consent_version"`
		*game.Results
	}{c.ID, c.Version, summary})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, d.URL+"/rest/v1/second_opinion_results", bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", d.Key)
	req.Header.Set("Prefer", "return=minimal")
	if runtime.GOOS == "js" {
		req.Header.Set("js.fetch:credentials", "omit")
		req.Header.Set("js.fetch:redirect", "error")
	}
	client := &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusCreated {
		return nil
	}
	if res.StatusCode == http.StatusConflict {
		var failure struct{ Code string }
		if json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&failure) == nil && failure.Code == "23505" {
			return nil
		}
	}
	return fmt.Errorf("results upload returned HTTP %d", res.StatusCode)
}
