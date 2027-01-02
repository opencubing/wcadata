package analysis

import (
	"slices"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

func TestScatterReferenceCuts(t *testing.T) {
	data := []chart.ScatterPoint{
		{Name: "In", X: 6000, Y: 7},
		{Name: "Too small", X: 4000, Y: 7},
		{Name: "Too slow", X: 6000, Y: 9},
		{Name: "On cutoffs", X: 5000, Y: 8},
	}
	scale := func(v float64) string { return locale.Compact(int(v)) }
	regular := chart.LogScatter("Regular", "", "", "People", scale, data, nil)
	c := chart.LogScatter("Quadrant", "", "", "People", scale, data, &chart.ScatterTarget{MinPeople: 5000, MaxSeconds: 8, Label: "Reference"})
	if c.Quadrant == nil || regular.Quadrant != nil {
		t.Fatal("only the requested scatter should have a quadrant")
	}
	in, small, slow, edge := c.Dots[0], c.Dots[1], c.Dots[2], c.Dots[3]
	x, y := c.Quadrant.X, c.Quadrant.Y
	if !(in.X > x && in.Y < y && small.X < x && slow.Y > y && edge.X == x && edge.Y == y) {
		t.Errorf("cutoffs (%g, %g) do not match plotted values: %+v", x, y, c.Dots)
	}
	if regular.Dots[0].Y <= regular.Dots[2].Y || !slices.EqualFunc(c.Rows, regular.Rows, slices.Equal[[]string]) {
		t.Error("standard ordering or export rows changed")
	}
}
