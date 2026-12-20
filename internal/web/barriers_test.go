package web

import (
	"fmt"
	"strings"
	"testing"
)

// Averages of 390+10p centiseconds in 2021, a second faster or slower in the other years.
func TestBarriers(t *testing.T) {
	var results []testResult
	for p := range 100 {
		for c, base := range []int{490, 390, 290} {
			results = append(results, testResult{0, c, p, base + 10*p, base + 10*p, 0})
		}
	}
	s := sectionsSnapshot(100, []uint32{20200101, 20210101, 20220101}, results)
	c, err := barriers(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatal("no chart")
	}
	if c.ID != "barriers" || c.Title != "How many people are this fast?" {
		t.Errorf("id %q title %q", c.ID, c.Title)
	}
	var names []string
	for _, l := range c.Lines {
		names = append(names, l.Name)
	}
	if want := "[Under 4 s Under 5 s Under 7 s]"; fmt.Sprint(names) != want {
		t.Errorf("series %s, want %s", names, want)
	}
	for i, want := range []string{
		"[2020 0.0% (0) 1.0% (1) 21.0% (21) 100]",
		"[2021 1.0% (1) 11.0% (11) 31.0% (31) 100]",
		"[2022 11.0% (11) 21.0% (21) 41.0% (41) 100]",
	} {
		if got := fmt.Sprint(c.Rows[i]); got != want {
			t.Errorf("row %d: got %s, want %s", i, got, want)
		}
	}
	if !strings.Contains(c.Note, "best Cube average was faster than each threshold") {
		t.Errorf("note %q", c.Note)
	}
	if !strings.Contains(c.Note, "2022 data are year to date") {
		t.Errorf("note %q", c.Note)
	}
	if want := "In 2021, 11 of 100 competitors with a valid result (11.0%) broke the 5 s threshold."; c.Observation != want {
		t.Errorf("observation %q, want %q", c.Observation, want)
	}
}

func TestBarriersInsufficient(t *testing.T) {
	var results []testResult
	for p := range 99 {
		results = append(results, testResult{0, 0, p, 390 + 10*p, 390 + 10*p, 0})
	}
	s := sectionsSnapshot(99, []uint32{20210101}, results)
	if c, err := barriers(s, 0); err != nil || c != nil {
		t.Errorf("chart %v, err %v", c, err)
	}
}

func TestBarriersNoTimeEvents(t *testing.T) {
	var results []testResult
	for p := range 100 {
		results = append(results, testResult{1, 0, p, 390 + 10*p, 390 + 10*p, 0})
	}
	s := sectionsSnapshot(100, []uint32{20210101}, results)
	// Event 1 is a time event here, so the same people do draw it.
	if c, err := barriers(s, 1); err != nil || c == nil {
		t.Errorf("time event: chart %v, err %v", c, err)
	}
	s.Events[1].Format = "number"
	if c, err := barriers(s, 1); err != nil || c != nil {
		t.Errorf("number event: chart %v, err %v", c, err)
	}
}

func TestRoundTime(t *testing.T) {
	for cs, want := range map[int]int{790: 800, 1031: 1000, 1485: 1500, 2861: 3000, 4466: 4500, 9118: 9000, 13687: 13500} {
		if got := roundTime(float64(cs)); got != want {
			t.Errorf("roundTime(%d) = %d, want %d", cs, got, want)
		}
	}
}
