package web

import (
	"testing"
)

func TestBestTiming(t *testing.T) {
	const copies, persons = 100, 4
	// Ten competitions, one every ten days, and one after the three years without competing.
	dates := []uint32{20170101, 20170111, 20170121, 20170131, 20170210, 20170220, 20170302, 20170312, 20170322, 20170401, 20200101}
	var results []testResult
	for i := range copies {
		add := func(competition, person, average int) {
			results = append(results, testResult{0, competition, i*persons + person, 500, average, 0})
		}
		for c := range 10 {
			first, last := 2000, 2000-10*c
			if c == 2 || c == 8 {
				first = 1000 // the first time is the one that counts
			}
			add(c, 0, first)
			add(c, 1, last)
			add(c, 2, last) // still competing
			if c > 0 {
				add(c, 3, last) // nine competitions with an average
			}
		}
		add(0, 3, -1)
		add(10, 2, -1)
	}
	c := bestTiming(sectionsSnapshot(copies*persons, dates, results), 0)
	want := map[int]string{2: "50.0%", 9: "50.0%"} // day 20 of 90 is in the third tenth
	for i, row := range c.Rows {
		share := want[i]
		if share == "" {
			share = "0.0%"
		}
		if row[1] != share {
			t.Errorf("%s: got %s, want %s", row[0], row[1], share)
		}
	}
}
