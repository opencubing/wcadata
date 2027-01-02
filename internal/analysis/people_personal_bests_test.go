package analysis

import (
	"fmt"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

func TestPersonalBests(t *testing.T) {
	const people = 100
	var dates []uint32
	for c := range 6 {
		dates = append(dates, 20200101+uint32(c))
	}
	var results []testResult
	add := func(competition, person, average int) {
		results = append(results, testResult{0, competition, person, 500, average, 0})
	}
	for p := range people {
		add(0, p, 1000)
		// The best round counts, and the order of the rounds does not matter.
		add(1, p, 900)
		add(1, p, 1100)
		// A competition without a valid average is not a visit.
		add(2, p, -1)
		// An equal average is not better.
		add(3, p, 900)
		if p < people/4 {
			add(4, p, 800)
		} else {
			add(4, p, 950)
		}
		// Too few people reach the fifth.
		if p > 0 {
			add(5, p, 700)
		}
	}
	c, err := personalBests(buildSnapshot(people, dates, results), 0)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprint(c.Rows), "[[2nd 100.0% 100 100 100] [3rd 0.0% 0 100 100] [4th 25.0% 25 100 100]]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestBestGroupNames(t *testing.T) {
	var names []string
	for g := range len(bestGroups) + 1 {
		names = append(names, bestGroupName(g, locale.Locale{Tag: "en"}))
	}
	if got, want := fmt.Sprint(names), "[2nd 3rd 4th 5th 6-10 11-20 21-30 31-50 51-100 101+]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
