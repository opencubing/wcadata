package web

import (
	"math"
	"strings"
)

// Wide bar charts are drawn in these units. The names under the bars are turned
// 45 degrees, so that twenty countries fit side by side.
const (
	barMinSlot    = 44  // room for a bar and the space around it
	barMinPlot    = 880 // fewer bars spread over this width
	barMaxWidth   = 56
	barPlotLeft   = 78 // the first name needs room at its left
	barPlotTop    = 24
	barPlotBottom = 280
	barNameLength = 22  // characters
	barNameHeight = 4.7 // of each character, once turned
	barTipWidth   = 190 // at least
	barTipLetter  = 8   // width of a bold character, with room for wider scripts
)

// bar is a column with its own name.
type bar struct {
	Name  string
	Value float64
	Text  string   // the value for people
	Tip   []string // more lines for the tooltip
	Row   []string // the rest of its row in the table
}

// barChart draws bars in the given order on an axis that starts at zero.
func barChart(title, note string, bars []bar, step float64, axis func(float64) string) *chart {
	highest, longest, widest := 0.0, 0, 0
	for _, b := range bars {
		highest = max(highest, b.Value)
		longest = max(longest, len([]rune(shorten(b.Name))))
		widest = max(widest, len([]rune(b.Name)))
	}
	top := max(1, math.Ceil(highest/step)) * step
	slot := max(barMinSlot, barMinPlot/float64(len(bars)))
	width := barPlotLeft + int(slot*float64(len(bars))) + 6
	c := &chart{
		Title: title, Note: note, Wide: true,
		Width: width, Height: barPlotBottom + 26 + int(barNameHeight*float64(longest)), TipWidth: max(barTipWidth, 20+barTipLetter*widest),
		Left: barPlotLeft, Right: float64(width - 4), Top: barPlotTop, Bottom: barPlotBottom,
	}
	for v := 0.0; v <= top; v += step {
		y := c.y(v, top)
		c.Grid = append(c.Grid, gridLine{Y: y, TextY: y + 4, Text: axis(v)})
	}
	for i, b := range bars {
		x := c.Left + float64(i)*slot
		c.Bands = append(c.Bands, band{X: round(x), Width: round(slot), Middle: round(x + slot/2)})
		middle, y := c.Bands[i].Middle, c.y(b.Value, top)
		c.Columns = append(c.Columns, column{Path: columnPath(middle, min(slot*0.68, barMaxWidth), y, c.Bottom)})
		c.Values = append(c.Values, label{middle, y - 6, b.Text})
		c.Names = append(c.Names, label{middle + 5, c.Bottom + 16, shorten(b.Name)})
		c.setTip(i, append([]string{b.Name}, b.Tip...)...)
		c.Rows = append(c.Rows, append([]string{b.Name, b.Text}, b.Row...))
	}
	return c
}

// shorten cuts a name that does not fit under its bar. The tooltip and the table
// have all of it.
func shorten(name string) string {
	runes := []rune(name)
	if len(runes) <= barNameLength {
		return name
	}
	return strings.TrimRight(string(runes[:barNameLength-1]), " ,") + "…"
}
