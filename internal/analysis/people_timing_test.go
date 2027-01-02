package analysis

import (
	"slices"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
)

func TestReturnTimingUsesFirstLaterDate(t *testing.T) {
	dates := []uint32{20250101, 20250101, 20250116, 20250117, 20250401, 20250402}
	var results []testResult
	for p := range 120 {
		results = append(results, testResult{0, 0, p, 900, 1100, 0})
	}
	results = append(results,
		testResult{0, 1, 0, 900, 1100, 0},
		testResult{1, 2, 1, -1, -1, 0},
		testResult{0, 3, 1, 900, 1100, 0},
		testResult{0, 4, 2, 900, 1100, 0},
		testResult{0, 5, 3, 900, 1100, 0},
	)
	s := buildSnapshot(120, dates, results)
	s.ExportDate = time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	_, _, c := debutInsights(s, EventUses(s))
	if c == nil {
		t.Fatal("missing return timing chart")
	}
	for _, want := range [][]string{
		{"0", "0.0%", "0", "120"},
		{"15", "0.8%", "1", "120"},
		{"30", "0.8%", "1", "120"},
		{"90", "1.7%", "2", "120"},
	} {
		if !slices.ContainsFunc(c.Rows, func(row []string) bool { return slices.Equal(row, want) }) {
			t.Errorf("missing %v from %v", want, c.Rows)
		}
	}
}

func TestFinalSpreadInterpolatesPairedChanges(t *testing.T) {
	e := chart.Summarize("Example", "333", []float64{20, -20, 10, -10})
	if e.Low != -12.5 || e.Mid != 0 || e.High != 12.5 {
		t.Errorf("unexpected quartiles: %+v", e)
	}
	c := finalSpreadChart([]chart.Spread{e})
	if !slices.Equal(c.Rows[0], []string{"Example", "-12.5%", "0.0%", "+12.5%", "4"}) {
		t.Errorf("unexpected interval row: %v", c.Rows[0])
	}
}
