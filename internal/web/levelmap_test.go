package web

import (
	"slices"
	"testing"
)

func TestLevelInOtherEvents(t *testing.T) {
	var results []testResult
	for p := range 200 {
		// Half average 9 s and half 11 s; only the fast half has averages in the second event.
		cube, other := 900, 300
		if p >= 100 {
			cube, other = 1100, -1
		}
		results = append(results, testResult{person: p, single: cube, average: cube}, testResult{event: 1, person: p, single: 250, average: other})
	}
	data := sectionsSnapshot(200, []uint32{20220101}, results)
	if c, err := levelInOtherEvents(data, 0, eventUses(data)); err != nil || c != nil {
		t.Fatalf("one level alone compares nothing: %v, %v", c, err)
	}
	for i := range results {
		if r := &results[i]; r.event == 1 && r.average < 0 {
			r.average = 400 + 100*(r.person%2)
		}
	}
	data = sectionsSnapshot(200, []uint32{20220101}, results)
	c, err := levelInOtherEvents(data, 0, eventUses(data))
	if err != nil || c == nil {
		t.Fatalf("missing chart: %v", err)
	}
	want := [][]string{{"8 to 10 s", "3.00", "100", "100"}, {"10 to 12 s", "4.50", "100", "100"}}
	if !slices.EqualFunc(c.Rows, want, slices.Equal) {
		t.Errorf("got %v, want %v", c.Rows, want)
	}
	if c.Heat[0][0].Tone != 4 {
		t.Errorf("everyone has an average, so the cell must be the darkest, not %d", c.Heat[0][0].Tone)
	}
}
