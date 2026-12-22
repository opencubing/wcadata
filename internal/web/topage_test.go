package web

import (
	"slices"
	"testing"
)

func TestTopAge(t *testing.T) {
	var results []testResult
	for p := range 100 {
		// The best result counts, and not the latest one.
		results = append(results,
			testResult{competition: 0, person: p, single: 800, average: 800}, testResult{competition: 1, person: p, single: 900, average: 900},
			testResult{event: 1, competition: 0, person: p, single: 300, average: 300}, testResult{event: 1, competition: 1, person: p, single: 200, average: 200})
	}
	data := sectionsSnapshot(100, []uint32{20210301, 20220401}, results)
	c, err := topAge(data, eventUses(data))
	if err != nil || c == nil {
		t.Fatalf("missing chart: %v", err)
	}
	want := [][]string{
		{"Small", "2022-04-01", "2022-04-01", "2022-04-01", "100"},
		{"Cube", "2021-03-01", "2021-03-01", "2021-03-01", "100"},
	}
	if !slices.EqualFunc(c.Rows, want, slices.Equal) {
		t.Errorf("got %v, want %v", c.Rows, want)
	}
}
