package analysis

import (
	"fmt"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestClosestFinals(t *testing.T) {
	final := snapshot.FinalRound
	var dates []uint32
	var results []testResult
	hold := func(date uint32, event, finals int, averages ...int) {
		for range finals {
			for person, average := range averages {
				results = append(results, testResult{event, len(dates), person, 500, average, final})
			}
			// Faster, but not in the final.
			results = append(results, testResult{event, len(dates), 5, 500, 100, snapshot.FirstRound})
			dates = append(dates, date)
		}
	}
	hold(20200101, 0, 30, 1000, 9000, 9000) // more than a year before the export
	hold(20220101, 0, 11, 1100, 1000, 1200) // 10%
	hold(20220102, 0, 10, 1000, 1000, 1200) // a tie
	hold(20220103, 0, 30, 1000, 9000, -1)   // too few valid averages
	hold(20220104, 1, 20, 1000, 1050, 1200)
	hold(20220105, 2, 19, 1000, 1010, 1200) // too few finals

	c, err := closestFinals(buildSnapshot(6, dates, results))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprint(c.Rows), "[[Small 5.0% 20] [Cube 10.0% 21]]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
