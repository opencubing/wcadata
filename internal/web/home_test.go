package web

import (
	"slices"
	"strings"
	"testing"
)

func TestHomeCharts(t *testing.T) {
	h, err := buildHome(testSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if want := "151 official results of 151 people in 2 competitions"; !strings.Contains(h.Summary, want) {
		t.Errorf("no %q in %q", want, h.Summary)
	}
	row := func(chart int, name string) []string {
		for _, r := range h.Charts[chart].Rows {
			if r[0] == name {
				return r
			}
		}
		return nil
	}
	// 150 people in 2020: nobody is 1,000th, and half of them are below 10.75.
	for _, tt := range []struct {
		chart int
		want  []string
	}{
		{0, []string{"2020", "9.00", "none", "10.75"}},
		{0, []string{"2021", "none", "none", "none"}},
		{1, []string{"10 to 15 seconds", "1"}},
		{2, []string{"2020", "150"}},
		{2, []string{"2021", "0"}},
		{2, []string{"2022", "1"}},
	} {
		if got := row(tt.chart, tt.want[0]); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", h.Charts[tt.chart].Title, got, tt.want)
		}
	}
}
