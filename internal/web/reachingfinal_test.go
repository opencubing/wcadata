package web

import (
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestReachingFinal(t *testing.T) {
	var results []testResult
	var dates []uint32
	// A field of each size. The faster half averages 8.50 and advances; the rest average 12.50.
	round := func(people int) {
		competition := len(dates)
		dates = append(dates, 20220101)
		for p := range people {
			average, advances := 850, p < people/2
			if !advances {
				average = 1250
			}
			results = append(results, testResult{competition: competition, person: p, single: average, average: average, flags: snapshot.FirstRound})
			if advances {
				results = append(results, testResult{competition: competition, person: p, single: 800, average: 800, flags: snapshot.FinalRound})
			}
		}
	}
	for range 5 {
		round(50)
		round(100)
		round(202)
	}
	// One round only: nobody had to get into the final.
	dates = append(dates, 20220101)
	for p := range 200 {
		results = append(results, testResult{competition: len(dates) - 1, person: p, single: 1250, average: 1250, flags: snapshot.FinalRound})
	}
	c := reachingFinal(sectionsSnapshot(202, dates, results), 0)
	if c == nil {
		t.Fatal("missing chart")
	}
	rows := map[string][]string{}
	for _, r := range c.Rows {
		rows[r[0]] = r[1:]
	}
	for name, want := range map[string][]string{
		"8 to 9 s":   {"100.0%", "100.0%", "100.0%", "125", "250", "505"},
		"12 to 13 s": {"0.0%", "0.0%", "0.0%", "125", "250", "505"},
		"9 to 10 s":  {"none", "none", "none", "0", "0", "0"},
	} {
		got := rows[name]
		for i := range want {
			if len(got) != len(want) || got[i] != want[i] {
				t.Errorf("%s: got %v, want %v", name, got, want)
				break
			}
		}
	}
}
