package analysis

import (
	"slices"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

func TestDuel(t *testing.T) {
	index, err := NewProfileIndex(buildSnapshot(3, []uint32{20200103, 20210116, 20220309}, []testResult{
		{0, 0, 0, 900, 1000, 0},
		{0, 0, 1, 1100, 1250, 0},
		{0, 1, 0, 700, -1, 0},
		{0, 1, 1, 1000, 1100, 0},
		{0, 2, 0, 850, 900, 0},
		{0, 2, 1, 700, 800, 0},
		{0, 2, 2, 700, 0, 0},
		{1, 0, 0, 300, 0, 0},
		{1, 0, 1, 400, 500, 0},
	}))
	if err != nil {
		t.Fatal(err)
	}
	d, ok := index.Duel([2]int{0, 1}, "", locale.Locale{Tag: "en"})
	if !ok || d.Progress == nil || d.Meetings == nil || d.Gaps == nil {
		t.Fatalf("missing charts: %+v", d)
	}
	for _, tc := range []struct {
		chart *chart.Chart
		want  [][]string
	}{
		{d.Progress, [][]string{{"2020", "10.00", "12.50"}, {"2021", "10.00", "11.00"}, {"2022", "9.00", "8.00"}}},
		// The first person has a DNF at the second competition.
		{d.Meetings, [][]string{
			{"Some", "1.00", "2022-03-09", "9.00 seconds", "8.00 seconds"},
			{"Some", "2.50", "2020-01-03", "10.00 seconds", "12.50 seconds"},
		}},
		// Only one of them has an average in the second event.
		{d.Gaps, [][]string{
			{"Cube", "11.1%", "P1", "average", "9.00 seconds", "8.00 seconds"},
			{"Small", "25.0%", "P0", "single", "3.00 seconds", "4.00 seconds"},
		}},
	} {
		if !slices.EqualFunc(tc.chart.Rows, tc.want, slices.Equal) {
			t.Errorf("%s: got %v, want %v", tc.chart.Name, tc.chart.Rows, tc.want)
		}
		if len(tc.chart.Head) != len(tc.want[0]) {
			t.Errorf("%s: header %v", tc.chart.Name, tc.chart.Head)
		}
	}
	if d, ok := index.Duel([2]int{0, 2}, "333", locale.Locale{Tag: "en"}); !ok || d.Gaps != nil || d.Meetings == nil {
		t.Errorf("one event in common: %+v", d)
	}
	if _, ok := index.Duel([2]int{0, 2}, "222", locale.Locale{Tag: "en"}); ok {
		t.Error("compared an event that only one of them has")
	}
}
