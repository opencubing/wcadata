package web

import (
	"slices"
	"testing"
)

func TestBreakingBarriers(t *testing.T) {
	const people = 230
	// The export is from 2022-06-15.
	dates := []uint32{20150110, 20150410, 20150411, 20200110, 20200111, 20200201}
	var results []testResult
	add := func(competition, person, average int) {
		results = append(results, testResult{0, competition, person, 500, average, 0})
	}
	for p := range people {
		switch {
		case p < 100:
			add(0, p, 3000)
			switch {
			case p < 20:
				add(1, p, 1999) // the last day of the third month
			case p < 30:
				add(2, p, 1400) // the first day of the fourth
			case p < 40:
				add(1, p, 2000) // not under the barrier
			case p < 45:
				add(3, p, 900) // the last day of the five years
			case p < 50:
				add(4, p, 900) // too late
			}
		case p < 200:
			add(0, p, 1700) // started under 20 seconds
		default:
			add(5, p, 3000) // without five years yet
			add(5, p, 900)
		}
	}
	c := breakingBarriers(sectionsSnapshot(people, dates, results), 0)
	if len(c.Rows) != 20 {
		t.Fatalf("%d rows", len(c.Rows))
	}
	for i, want := range map[int][]string{
		0:  {"3", "20.0%", "0.0%", "0.0%", "20", "0", "0"},
		1:  {"6", "30.0%", "5.0%", "0.0%", "30", "10", "0"},
		19: {"60", "35.0%", "7.5%", "2.5%", "35", "15", "5"},
	} {
		if !slices.Equal(c.Rows[i], want) {
			t.Errorf("got %v, want %v", c.Rows[i], want)
		}
	}
	if want := "Within five years, 35.0% broke 20 seconds, 7.5% broke 15 and 2.5% broke 10. Half of those who made it had done so by month 3, 4 and 60."; c.Observation != want {
		t.Errorf("got %q, want %q", c.Observation, want)
	}
	if c := breakingBarriers(sectionsSnapshot(99, dates, crowd(0, 0, nil)), 0); c != nil {
		t.Error("a chart without people")
	}
}
