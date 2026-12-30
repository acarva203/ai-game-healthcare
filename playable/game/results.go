package game

// Results is the complete allowlist for sharing. Never marshal a Visit, Event,
// saved shift or PerformanceReview into a request. Those contain text and dates.
type Results struct {
	Visits  map[string]VisitResult `json:"visits"`
	Outcome string                 `json:"outcome"`
	Habit   string                 `json:"habit"`
}

// Responses use the numbers shown to the player. Zero means the branch did
// not occur. Seconds follow the same five positions and include pauses.
type VisitResult struct {
	Opening       int    `json:"opening"`
	FollowUp      int    `json:"follow_up"`
	Diagnosis     int    `json:"diagnosis"`
	Plan          int    `json:"plan"`
	Callback      int    `json:"callback"`
	Seconds       [5]int `json:"seconds"`
	WhyDiagnosis  int    `json:"why_diagnosis"`
	WhyPlan       int    `json:"why_plan"`
	ChartRechecks int    `json:"chart_rechecks"`
	Transcript    int    `json:"transcript"`
	Reference     int    `json:"reference"`
	Source        int    `json:"source"`
}

func (s *Shift) Results() *Results {
	review := s.Review()
	if review == nil {
		return nil
	}
	r := &Results{Visits: make(map[string]VisitResult), Habit: review.HabitCode}
	for _, v := range s.Visits() {
		r.Visits[v.Patient.ID] = summarize(v)
	}
	switch r.Visits["luis"].Callback {
	case 0:
		r.Outcome = "immediate_assessment"
	case 1:
		r.Outcome = "amputation"
	case 2:
		r.Outcome = "callback_rescue"
	}
	return r
}

func summarize(v *Visit) VisitResult {
	var r VisitResult
	slots := map[Step]int{Opening: 0, FollowUp: 1, Diagnosis: 2, Plan: 3, Callback: 4}
	answers := [...]*int{&r.Opening, &r.FollowUp, &r.Diagnosis, &r.Plan, &r.Callback}
	var starts [5]int64
	var why [2]bool
	var transcript, source, invited bool
	tab := "intake"
	decision := 0
	// Count openings, not clicks on the active tab, closes, or inspection
	// after the last decision. Returning from a chart keeps the original time.
	for _, e := range v.events {
		if decision == len(v.Decisions) {
			break
		}
		switch Step(e.Action) {
		case Intro:
			invited = true
		case Preview:
			if invited {
				r.ChartRechecks++
			}
		case Opening, FollowUp, Diagnosis, Callback:
			slot := slots[Step(e.Action)]
			if starts[slot] == 0 {
				starts[slot] = e.Time
			}
		case "choose":
			d := v.Decisions[decision]
			decision++
			i := slots[d.Step]
			*answers[i] = d.Index + 1
			r.Seconds[i] = int(min(600, max(0, d.Time-starts[i])/1000))
			if d.Step == Diagnosis {
				starts[slots[Plan]] = d.Time
			}
		case "why":
			i := e.Value.(int)
			why[i] = !why[i]
			if why[i] {
				if i == 0 {
					r.WhyDiagnosis++
				} else {
					r.WhyPlan++
				}
			}
		case "source":
			source = !source
			if source {
				r.Source++
			}
		case "transcript":
			transcript = !transcript
			if transcript {
				r.Transcript++
			}
		case "tab":
			if next := e.Value.(string); next != tab {
				tab = next
				switch tab {
				case "transcript":
					r.Transcript++
				case "reference":
					r.Reference++
				}
			}
		}
	}
	for _, count := range []*int{&r.WhyDiagnosis, &r.WhyPlan, &r.ChartRechecks, &r.Transcript, &r.Reference, &r.Source} {
		*count = min(*count, 99)
	}
	return r
}
