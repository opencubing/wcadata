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
	var axis []string
	for _, g := range c.Grid {
		axis = append(axis, g.Text)
	}
	if want := []string{"0", "200", "400", "600", "800", "1,000"}; !slices.Equal(axis, want) {
		t.Errorf("axis %v, want %v", axis, want)
	}
	if c.Cap.Text != "1,000" || c.Cap.X != c.Bands[1].Middle {
		t.Errorf("cap %+v", c.Cap)
	}
	const capHeight = 10
	if c.Cap.Y < capHeight {
		t.Errorf("the label over the tallest column starts at %g, above the chart", c.Cap.Y-capHeight)
	}
	if middle := (c.Grid[2].Y + c.Grid[3].Y) / 2; c.y(500, 1000) != middle {
		t.Errorf("column at %g, want %g", c.y(500, 1000), middle)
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

func TestColumnChartCapFits(t *testing.T) {
	values := make([]int, 18)
	values[17] = 6490
	c := columnChart("T", "", "", make([]string, 18), values, "People")
	if right := c.Cap.X + float64(len(c.Cap.Text))*capDigit/2; right > chartWidth {
		t.Errorf("the label ends at %g of %d", right, chartWidth)
	}
}
