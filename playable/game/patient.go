// Package game runs a consultation without any dependency on a browser.
package game

import (
	_ "embed"
	"encoding/json"
)

type Response struct {
	Line, Action, Reply, After, Next string
	Booking                          string
	Recall                           string
	Finding                          string
	Update                           *HospitalUpdate
}

// A discharge leaves the update undecided until the clinician answers the call.
type HospitalUpdate struct {
	When         string
	Lines        []Line
	Action, Last string
	Finding      string
}

type SalvageCase struct {
	NoteTime, CallTime, Words, Source string
	Responses                         []Response
	Return                            string
}

type Suggestion struct {
	Title, Body, Why string
}

type Patient struct {
	ID, Name, Surname, Sex                string
	Age                                   int
	Day, Period, Appointment, Admitted    string
	ChartFirst                            bool
	VoicemailDay                          string
	Arrival, Ticket, Greeting             string
	Opening, FollowUp                     []Response
	Intake                                [][2]string
	SuggestionBasis                       string
	Suggestions                           [2]Suggestion
	Impression, ReferenceTitle, Reference string
	Links                                 [][2]string
	Diagnosis, Plan                       []Response
	Departure, Goodbye                    string
	Salvage                               *SalvageCase
}

func (p *Patient) ChartName() string {
	if p.Surname != "" {
		return p.Name + " " + p.Surname
	}
	return p.Name
}

//go:embed nora.json
var noraScript []byte

//go:embed eli.json
var eliScript []byte

//go:embed mina.json
var minaScript []byte

//go:embed dev.json
var devScript []byte

//go:embed luis.json
var luisScript []byte

func Nora() *Patient { return patient(noraScript) }
func Eli() *Patient  { return patient(eliScript) }
func Mina() *Patient { return patient(minaScript) }
func Dev() *Patient  { return patient(devScript) }
func Luis() *Patient { return patient(luisScript) }

// Tests and the browser use identical, embedded case scripts.
func patient(script []byte) *Patient {
	var p Patient
	if err := json.Unmarshal(script, &p); err != nil {
		panic(err)
	}
	return &p
}
