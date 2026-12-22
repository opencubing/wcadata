package web

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestAxisStep(t *testing.T) {
	for highest, want := range map[float64]float64{0: 1, 4: 1, 5: 1, 6: 2, 41.2: 10, 100: 20, 101: 50, 82_345: 20_000} {
		if got := axisStep(highest); got != want {
			t.Errorf("axisStep(%g) = %g, want %g", highest, got, want)
		}
	}
}

func TestColumnChart(t *testing.T) {
	c := columnChart("T", "", "", []string{"a", "b", "c"}, []int{0, 1000, 500}, "People")
	if len(c.Grid) != 4 || slices.ContainsFunc(c.Grid, func(g gridLine) bool { return g.Text != "" }) {
		t.Errorf("expected four guides without axis labels: %+v", c.Grid)
	}
	if len(c.Values) != 2 || c.Values[0].Text != "1,000" || c.Values[0].X != c.Bands[1].Middle || c.Values[0].Y >= c.Top {
		t.Errorf("expected the values centered above their bars: %+v", c.Values)
	}
	if v := c.Values[1]; v.Text != "500" || v.Y >= c.y(500, 1000) {
		t.Errorf("expected a label above the second bar: %+v", v)
	}
	if got := c.Rows[2]; !slices.Equal(got, []string{"c", "500"}) {
		t.Errorf("table row %v", got)
	}
}

func TestLineChartGap(t *testing.T) {
	gap := math.NaN()
	c := lineChart("T", "", "", []string{"2003", "2004", "2005"}, []series{{"Best", []float64{gap, 10, 8}}, {"Last", []float64{20, gap, 18}}},
		scale{text: timeText, axis: timeText, step: axisStep})
	if path := c.Lines[0].Path; strings.Count(path, "M") != 1 || strings.Count(path, "L") != 1 {
		t.Errorf("a line must start at its first value: %s", path)
	}
	if path := c.Lines[1].Path; strings.Count(path, "M") != 2 {
		t.Errorf("a line must not cross years without data: %s", path)
	}
	if got := c.Rows[0]; !slices.Equal(got, []string{"2003", "none", "20.00"}) {
		t.Errorf("table row %v", got)
	}
	if n := len(c.Bands[1].Points); n != 1 {
		t.Errorf("%d points in 2004, want 1", n)
	}
}

func TestDenseColumnsKeepExactCountsInTable(t *testing.T) {
	values := make([]int, 23)
	values[22] = 61_432
	c := columnChart("T", "", "", make([]string, len(values)), values, "People")
	if len(c.Values) != 1 || c.Values[0].Text != "61.4K" || c.Rows[22][1] != "61,432" {
		t.Errorf("labels %+v, last row %v", c.Values, c.Rows[22])
	}
}

func TestSignedBarsIncludeZeroAndLabelBothSides(t *testing.T) {
	c := barChart("T", "", []bar{
		{Name: "Up", Value: 100, Text: "+100%"},
		{Name: "Down", Value: -100, Text: "-100%"},
	}, 20)
	zero := (c.Top + c.Bottom) / 2
	if len(c.Grid) != 4 || !slices.ContainsFunc(c.Grid, func(g gridLine) bool { return g.Y == zero }) {
		t.Errorf("expected four guides including the zero line: %+v", c.Grid)
	}
	if len(c.Values) != 2 || c.Values[0].Y >= c.Top || c.Values[1].Y <= c.Bottom {
		t.Errorf("labels not beyond the ends of the bars: %+v", c.Values)
	}
}

func TestEndLabelsLeaveRoomAndCutLongNames(t *testing.T) {
	text := func(float64) string { return "2.69" }
	one := []series{{"Competitions per participant", []float64{1}}}
	if labels, _ := endLabels(one, text, 90); labels[0] != "" {
		t.Errorf("a single line repeats its name: %q", labels[0])
	}
	labels, space := endLabels(append(one, series{"Median", []float64{1}}), text, 90)
	if labels[1] != "Median" || !strings.HasSuffix(labels[0], "…") || space > 125 {
		t.Errorf("labels %q take %v", labels, space)
	}
}

func TestZeroPercentInEveryLanguage(t *testing.T) {
	for text, want := range map[string]bool{"0%": true, "0\u00a0%": true, "%0": true, "10%": false, "-20\u00a0%": false} {
		if got := (label{Text: text}).ZeroPercent(); got != want {
			t.Errorf("%q: got %v", text, got)
		}
	}
}
