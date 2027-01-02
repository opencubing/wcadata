package analysis

import (
	"fmt"
	"testing"
)

func TestDebutProgress(t *testing.T) {
	const people = 303
	dates := []uint32{20180101, 20190101, 20190102, 20200101, 20200102, 20210601}
	var results []testResult
	add := func(competition, person, average int) {
		results = append(results, testResult{0, competition, person, 500, average, 0})
	}
	for p := range people {
		switch {
		case p < 100: // the best average of the first competition decides the group
			add(0, p, 2100)
			add(0, p, 1900)
			add(1, p, 1700)
			add(3, p, 1400) // the last day of the second year
			add(4, p, 900)  // too late
		case p < 200:
			add(0, p, -1)
			add(0, p, 2000)
			add(1, p, 1500)
			add(2, p, 1800)
		case p < 202: // stopped at the end of the first year
			add(0, p, 2400)
			add(1, p, 1000)
		case p < 301: // one person short
			add(0, p, 1100)
			add(2, p, 1000)
		default: // no full two years of follow-up
			add(5, p, 2200)
		}
	}
	// The export is of 2022.
	c := debutProgress(buildSnapshot(people, dates, results), 0)
	if c == nil {
		t.Fatal("no chart")
	}
	if got, want := fmt.Sprint(c.Rows), "[[15 to 20 s 14.00 100 100] [20 to 25 s 15.00 100 102]]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
