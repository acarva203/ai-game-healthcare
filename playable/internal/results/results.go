// Package results sends a single, consented summary to the game's results endpoint.
// All gameplay, progress and review generation work without this package.
package results

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"runtime"
	"time"

	"secondopinion/game"
)

const Version = 1

var (
	destinationID = regexp.MustCompile(`^[0-9a-f]{64}$`)
	uuid          = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
)

type Destination struct {
	Origin, ID string
}

func (d Destination) Enabled() bool {
	origin, err := url.Parse(d.Origin)
	return err == nil && origin.Scheme == "https" && origin.Hostname() != "" &&
		d.Origin == "https://"+origin.Host && destinationID.MatchString(d.ID)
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
	return Consent{Project: "sheets:" + d.ID, ID: fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), Version: Version}
}

func (d Destination) Accepts(c Consent) bool {
	return d.Enabled() && c.Project == "sheets:"+d.ID && c.Version == Version && uuid.MatchString(c.ID)
}

// The submission ID makes an explicit retry safe even when the first receipt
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
	req, err := http.NewRequest(http.MethodPost, d.Origin+"/api/results", bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Results-Destination", d.ID)
	if runtime.GOOS == "js" {
		req.Header.Set("js.fetch:credentials", "omit")
		req.Header.Set("js.fetch:redirect", "error")
	}
	client := &http.Client{Timeout: 22 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("results upload returned HTTP %d", res.StatusCode)
	}
	var receipt struct {
		SubmissionID string `json:"submission_id"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&receipt); err != nil || receipt.SubmissionID != c.ID {
		return fmt.Errorf("results upload returned an invalid receipt")
	}
	return nil
}
