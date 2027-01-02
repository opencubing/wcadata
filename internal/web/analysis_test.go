package web

import (
	"slices"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

func TestScatterReferenceCuts(t *testing.T) {
	data := []scatterPoint{
		{name: "In", x: 6000, y: 7},
		{name: "Too small", x: 4000, y: 7},
		{name: "Too slow", x: 6000, y: 9},
		{name: "On cutoffs", x: 5000, y: 8},
	}
	scale := func(v float64) string { return locale.Compact(int(v)) }
	regular := logScatterChart("Regular", "", "", "People", scale, data, nil)
	c := logScatterChart("Quadrant", "", "", "People", scale, data, &scatterTarget{5000, 8, "Reference"})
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
