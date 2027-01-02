package analysis

import (
	"slices"
	"testing"
)

func TestComebacks(t *testing.T) {
	var results []testResult
	add := func(competition, person, average int) {
		results = append(results, testResult{Competition: competition, Person: person, Single: average, Average: average})
	}
	for p := range 200 {
		before, after := 900, 990
		if p >= 100 {
			before, after = 1600, 1440
		}
		add(0, p, before-100) // an older and better average is not the one compared
		add(1, p, before)
		add(1, p, before+50)
		add(2, p, after)
		add(2, p, after+50)
		add(3, p, 700) // the second competition after the break does not count
	}
	for p := 200; p < 300; p++ { // never away for two years
		add(2, p, 1100)
		add(3, p, 1200)
	}
	c := comebacks(buildSnapshot(300, []uint32{20180101, 20190615, 20210615, 20211201}, results), 0)
	if c == nil {
		t.Fatal("missing chart")
	}
	want := [][]string{
		{"Under 10 s", "+10.0%", "+10.0%", "+10.0%", "100", "100.0%"},
		{"15 to 20 s", "-10.0%", "-10.0%", "-10.0%", "100", "0.0%"},
	}
	if !slices.EqualFunc(c.Rows, want, slices.Equal) {
		t.Errorf("got %v, want %v", c.Rows, want)
	}
}
