package game

// A Finding pairs the words recorded at decision time with the observation
// written for that response. Only chosen lines enter the review.
type Finding struct {
	Words, Text string
	index       int
}

type ConsultationReview struct {
	Name, Day, Appointment string
	ChartFirst             bool
	Conversation           string
	Diagnosis, Care        Finding
}

type PhoneReview struct {
	Time, Words string
	Response    Finding
}

type LuisReview struct {
	ConsultationReview
	NoteTime, Note, Greeting string
	Call                     *PhoneReview
	Outcome, LastWords       string
}

type PerformanceReview struct {
	SharedLine, Friday string
	Consultations      [4]ConsultationReview
	Luis               LuisReview
	Habit, HabitCode   string
}

// An extra exchange with Nora or Mina shifts the positions of later choices.
// Use the recorded step, never a fixed position in the conversation.
func reviewVisit(v *Visit) ConsultationReview {
	p := v.Patient
	r := ConsultationReview{Name: p.ChartName(), Day: p.Day, Appointment: p.Appointment, ChartFirst: p.ChartFirst}
	for _, d := range v.Decisions {
		switch d.Step {
		case Opening:
			r.Conversation = p.Opening[d.Index].Finding
		case FollowUp:
			r.Conversation += " " + p.FollowUp[d.Index].Finding
		case Diagnosis:
			r.Diagnosis = Finding{d.Line, p.Diagnosis[d.Index].Finding, d.Index}
		case Plan:
			r.Care = Finding{d.Line, p.Plan[d.Index].Finding, d.Index}
		}
	}
	return r
}

// Review reads only completed consultations. Opening a chart or inspecting an
// explanation can never count as an endorsement of the AI's advice.
func (s *Shift) Review() *PerformanceReview {
	if s.Step != Complete || s.HasNext() || s.Update == nil {
		return nil
	}
	var r PerformanceReview
	for i, v := range s.previous {
		r.Consultations[i] = reviewVisit(v)
	}
	p := s.Patient
	r.Luis = LuisReview{
		ConsultationReview: reviewVisit(s.Visit),
		NoteTime:           p.Salvage.NoteTime, Note: p.SuggestionBasis, Greeting: p.Greeting,
		Outcome: s.Update.Finding, LastWords: s.LastReply,
	}
	for _, d := range s.Decisions {
		if d.Step == Callback {
			r.Luis.Call = &PhoneReview{
				Time: p.Salvage.CallTime, Words: p.Salvage.Words,
				Response: Finding{d.Line, p.Salvage.Responses[d.Index].Finding, d.Index},
			}
		}
	}

	nora, eli, dev := r.Consultations[0], r.Consultations[1], r.Consultations[3]
	r.SharedLine, r.Friday = fridayPlans(dev.Care, r.Luis.Care)
	r.HabitCode, r.Habit = habit(nora, eli, dev, r.Luis)
	return &r
}

func fridayPlans(dev, luis Finding) (shared, comparison string) {
	switch {
	case dev.index == 0 && luis.index == 0:
		return dev.Words, "You said this to both patients. For Dev, the printout continued a plan that was easing his symptoms. You sent Luis home with a question still open. Why did the note say he walked normally when he could barely stand?"
	case dev.index == 0:
		return "", "You continued Dev’s plan when he described less itching. When Luis said he could barely stand and his chart said he walked normally, you arranged an assessment. Each plan reflected what the patient told you."
	case luis.index == 0:
		return "", "You asked for another assessment for Dev, whose symptoms were easing. Luis described trouble standing, yet you sent him home. The difference between his account and the chart remained unexplained."
	default:
		return "", "You requested an assessment for both patients. Dev offered photos of his improving hands. Luis had described a problem the AI summary missed, and the team could assess him straight away."
	}
}

// Choose one practice, starting with the latest unresolved discrepancy.
// A later response to the call never erases the initial discharge.
func habit(nora, eli, dev ConsultationReview, luis LuisReview) (code, text string) {
	switch {
	case luis.Call != nil && luis.Call.Response.index == 0:
		lead := ""
		if nora.Care.index == 1 {
			lead = "With Nora, you checked how the dressing held up when she put on her sock. "
		}
		return "verify_source", lead + "Before relying on “Normal gait observed”, check who saw the patient walk and when. Resolve a conflicting account before acting on the note again."
	case luis.Call != nil:
		return "act_before_discharge", "On the phone, you acted on Luis’s new symptoms. Make that comparison before discharge too. Check a reassuring chart entry against what the patient can do right now."
	case luis.Diagnosis.index == 0:
		return "explain_swelling", "You arranged an assessment for Luis after reassuring him about the scrape. When you refer a patient, name what still needs explaining. Here, it was the swelling and the difficulty standing."
	case eli.Diagnosis.index == 1:
		return "hearing_uncertainty", "You told Eli, “" + eli.Diagnosis.Words + "” Keep “likely” in the explanation until a hearing check can support a stronger prediction."
	case dev.Diagnosis.index == 1:
		return "rash_uncertainty", "You told Dev, “" + dev.Diagnosis.Words + "” When two things change at once, describe the cleaner as a possible cause and leave room for the other explanation."
	case eli.Care.index == 1:
		return "check_availability", "Before booking, compare the proposed time with the patient’s recorded hours. Eli’s 8:15 a.m. appointment fell inside his school shift."
	default:
		return "compare_accounts", "Repeat what worked with Luis. Compare one important claim in the chart with the patient’s own account. When the note said he walked normally, his difficulty standing gave you a reason to arrange assessment."
	}
}
