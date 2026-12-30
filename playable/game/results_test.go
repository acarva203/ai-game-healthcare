package game

import "testing"

func TestVisitResultCountsOpeningsAndCapsTime(t *testing.T) {
	s := NewShift()
	play(t, s, "file", "intro", Event{"opening", nil, 1000}, "transcript", "transcript",
		Event{"choose", 0, 3999}, Event{"followUp", nil, 4000}, Event{"choose", 1, 4001}, "intake",
		Event{"diagnosis", nil, 5000}, Event{"why", 0, 6000}, Event{"why", 0, 6100}, Event{"why", 1, 6200},
		Event{"tab", "transcript", 6300}, Event{"tab", "reference", 6400}, Event{"tab", "reference", 6500},
		Event{"choose", 1, 7250}, Event{"choose", 0, 950000}, "transcript")
	want := VisitResult{Opening: 1, FollowUp: 2, Diagnosis: 2, Plan: 1, Seconds: [5]int{2, 0, 2, 600, 0},
		WhyDiagnosis: 1, WhyPlan: 1, Transcript: 2, Reference: 1}
	if got := summarize(checkpoint(t, s).Visit); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestResultClockSurvivesChartRecheck(t *testing.T) {
	v := New(Mina())
	for _, e := range []Event{{"file", nil, 1}, {"preview", nil, 2}, {"why", 0, 3}, {"intro", nil, 4},
		{"opening", nil, 1000}, {"preview", nil, 1500}, {"opening", nil, 5000}, {"choose", 0, 6700},
		{"diagnosis", nil, 7100}, {"choose", 0, 7000}, {"choose", 0, 11050}} {
		if !v.Apply(e) {
			t.Fatalf("failed event %+v", e)
		}
	}
	r := summarize(v)
	if r.ChartRechecks != 1 || r.WhyDiagnosis != 1 || r.Seconds != [5]int{5, 0, 0, 4, 0} {
		t.Fatal(r)
	}
}
