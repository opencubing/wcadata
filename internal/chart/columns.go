package chart

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

func Columns(title, note, color string, names []string, values []int, unit string) *Chart {
	return LocalColumns((locale.Locale{Tag: "en"}), title, note, color, names, values, unit)
}

func LocalColumns(l locale.Locale, title, note, color string, names []string, values []int, unit string) *Chart {
	highest := float64(slices.Max(values))
	top := AxisTop(highest, max(1, AxisStep(highest)))
	c := New(title, note, color, CardWidth, CardHeight, ColumnInset, CardWidth-ColumnInset, plotTop, plotBottom, 0, 0, len(values), nil)
	c.TipMain = 1
	c.barGuides(c.Bottom)
	var labeled []int
	for i, v := range values {
		b := c.Bands[i]
		width, y := max(0, min(b.Width-2, 24)), c.Y(float64(v), top)
		text := locale.FormatCount(v)
		c.Columns = append(c.Columns, Column{Path: columnPath(b.Middle, width, y, c.Bottom)})
		if v > 0 {
			labeled = append(labeled, i)
		}
		c.SetTip(i, c.Top, 0, l.Count(v), names[i])
		c.Rows = append(c.Rows, []string{names[i], text})
	}
	slices.SortStableFunc(labeled, func(a, b int) int { return cmp.Compare(values[b], values[a]) })
	for _, i := range labeled {
		b := c.Bands[i]
		y := c.Y(float64(values[i]), top)
		text := l.CompactLabel(c.barCountText(values[i], 2.2*b.Width), values[i])
		// A label wider than its bar must not run over a taller neighbor.
		half := c.barLabelWidth(text) / 2
		if slices.ContainsFunc(labeled, func(j int) bool {
			other := c.Bands[j]
			return values[j] > values[i] && math.Abs(other.Middle-b.Middle) < half+min(other.Width-2, 24)/2+1 && c.Y(float64(values[j]), top) < y-5
		}) {
			continue
		}
		c.addBarValue(i, y, c.Bottom, text)
	}
	c.Head = []string{"", unit}
	return c
}

func columnPath(middle, width, top, bottom float64) string {
	r := min(4, width/2, bottom-top)
	left, right := middle-width/2, middle+width/2
	return fmt.Sprintf("M%g %gV%gQ%g %g %g %gH%gQ%g %g %g %gV%gZ", Round(left), bottom, Round(top+r),
		Round(left), top, Round(left+r), top, Round(right-r), Round(right), top, Round(right), Round(top+r), bottom)
}

func HorizontalColumns(c *Chart) {
	icons := 0.0
	for _, b := range c.Bands {
		if b.Icon != "" {
			icons = barIcon + 8
		}
	}
	for i := range c.Bands {
		b := &c.Bands[i]
		b.Focus = b.Path == "" && b.Icon == ""
		c.Labels = append(c.Labels, Label{b.Middle, c.Bottom + 18 + icons, c.Rows[i][0]})
	}
	c.Names, c.Height = nil, int(c.Bottom+30+icons)
}
