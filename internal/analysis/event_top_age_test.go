package analysis

import (
	"slices"
	"testing"
)

func TestTopAge(t *testing.T) {
	var results []testResult
	for p := range 100 {
		// The best result counts, and not the latest one.
		results = append(results,
			testResult{Competition: 0, Person: p, Single: 800, Average: 800}, testResult{Competition: 1, Person: p, Single: 900, Average: 900},
			testResult{Event: 1, Competition: 0, Person: p, Single: 300, Average: 300}, testResult{Event: 1, Competition: 1, Person: p, Single: 200, Average: 200})
	}
	data := buildSnapshot(100, []uint32{20210301, 20220401}, results)
	c, err := topAge(data, EventUses(data))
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
