package analysis

import (
	"fmt"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestPodiumFinishers(t *testing.T) {
	const copies, persons = 100, 10
	final := snapshot.FinalRound
	var dates []uint32
	var results []testResult
	for i := range copies {
		add := func(competition, event, person, single, average int, flags snapshot.Flags) {
			results = append(results, testResult{event, 2*i + competition, i*persons + person, single, average, flags})
		}
		dates = append(dates, 20200101, 20200201)
		// The better single breaks the tie between 1 and 2, and 3 shares the third place with 1.
		add(0, 0, 0, 900, 1000, final)
		add(0, 0, 1, 850, 1200, final)
		add(0, 0, 2, 800, 1200, final)
		add(0, 0, 3, 850, 1200, final)
		add(0, 0, 4, 860, 1200, final)
		// A fast single without a valid average comes last.
		add(0, 0, 5, 500, -1, final)
		// The best single decides, and a DNF has no place even in a small final.
		add(1, 1, 5, 700, 0, final)
		add(1, 1, 4, 900, 800, final)
		add(1, 1, 6, -1, -1, final)
		// Not a final.
		add(0, 0, 7, 500, 600, snapshot.FirstRound)
	}
	s := buildSnapshot(copies*persons, dates, results)
	s.Events[1].ID = "333bf"
	competitions, _ := competitionAttendance(s)
	c := podiumFinishers(s, competitions)
	// 0, 1, 2 and 3 of the six people with one competition, and 4 and 5 with two.
	if got, want := fmt.Sprint(c.Rows), "[[1 66.7% 400 600 66.7%] [2 100.0% 200 200 0.0%]]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
