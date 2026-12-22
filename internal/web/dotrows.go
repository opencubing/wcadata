package web

import (
	"math"
	"slices"
)

const (
	rowHeight     = 27
	rowsWidth     = 740
	rowsTop       = 18
	rowValueRoom  = 52
	rowNameLength = 28 // characters
)

// dotRow is a line from one value to another, with a dot at the second one.
type dotRow struct {
	name, icon, path string
	from, to         float64
	text             string
	tip, row         []string
}

// dotChart puts one row under another. With a legend, its first color is the one of the values and
// the second one marks where the lines start.
func dotChart(title, note string, rows []dotRow, low, high, step float64, axis func(float64) string, parts []legend) *chart {
	left := 0.0
	for i := range rows {
		left = max(left, textWidth(shortenTo(rows[i].name, rowNameLength)))
	}
	left += intervalIcon + 18
	c := newSizedChart(title, note, "", rowsWidth, rowsTop+rowHeight*len(rows)+28, left, rowsWidth-rowValueRoom, rowsTop, float64(rowsTop+rowHeight*len(rows)), 0, 0, len(rows), nil)
	c.Wide, c.PlainTips, c.TipMain, c.Legend = true, true, 2, parts
	xAt := func(v float64) float64 { return round(c.Left + (v-low)/(high-low)*(c.Right-c.Left)) }
	for i := range int(math.Round((high-low)/step)) + 1 {
		v := low + float64(i)*step
		c.Labels = append(c.Labels, label{xAt(v), c.Bottom + 17, axis(v)})
	}
	for i, r := range rows {
		y := float64(rowsTop + rowHeight*i + rowHeight/2)
		start, end := xAt(r.from), xAt(r.to)
		mark := interval{Name: shortenTo(r.name, rowNameLength), Icon: r.icon, Low: min(start, end), Mid: end, High: max(start, end), Y: y, LabelX: c.AxisX(),
			Value: r.text, ValueX: max(start, end) + 10}
		if len(parts) > 1 {
			mark.Color, mark.Start, mark.StartColor = parts[0].Color, start, parts[1].Color
			if room := textWidth(r.text) * 1.1; end < start && end-10-room > c.Left {
				mark.ValueX, mark.ValueLeft = end-10, true
			}
		}
		c.Intervals = append(c.Intervals, mark)
		c.Bands[i] = band{Width: rowsWidth, Middle: end, HitY: y - rowHeight/2, HitHeight: rowHeight, LinkIcon: r.icon, Path: r.path, Text: r.name + ": " + r.text}
		c.setTip(i, y-10, 8, slices.Concat([]string{r.name, r.text}, r.tip)...)
		c.Rows = append(c.Rows, append([]string{r.name, r.text}, r.row...))
	}
	return c
}
