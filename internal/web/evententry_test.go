package web

import (
	"fmt"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestEventEntry(t *testing.T) {
	const copies, persons = 100, 4
	// The export is from June 15, 2022, so debuts count from June 16, 2012 to June 15, 2017.
	dates := []uint32{20110101, 20150101, 20160101, 20170101, 20200102, 20220101}
	var results []testResult
	for i := range copies {
		add := func(event, competition, person int) {
			results = append(results, testResult{event, competition, i*persons + person, -1, -1, snapshot.FirstRound})
		}
		add(0, 0, 0) // a debut before the cohort
		add(1, 0, 0)
		add(2, 0, 0)
		add(0, 1, 1)
		add(0, 2, 1)
		add(1, 3, 1)
		add(1, 1, 2)
		add(0, 5, 2) // more than five years later
		add(0, 4, 3) // a debut after the cohort
		add(1, 5, 3)
		add(2, 4, 1) // an event without recent results
	}
	s := sectionsSnapshot(copies*persons, dates, results)
	uses := eventUses(s)
	uses[2].recent = 0
	c := eventEntry(s, uses)
	if got, want := fmt.Sprint(c.Rows), "[[3x3 1 100.0% 100] [2x2 2 50.0% 200]]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
