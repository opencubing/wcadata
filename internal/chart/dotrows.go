package chart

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

// DotRow is a line from one value to another, with a dot at the second one.
type DotRow struct {
	Name, Icon, Path string
	From, To         float64
	Text             string
	Tip, Row         []string
}

// DotRows puts one row under another. With a legend, its first color is the one of the values and
// the second one marks where the lines start.
func DotRows(title, note string, rows []DotRow, low, high, step float64, axis func(float64) string, parts []Legend) *Chart {
	left := 0.0
	for i := range rows {
		left = max(left, textWidth(shortenTo(rows[i].Name, rowNameLength)))
	}
	left += intervalIcon + 18
	c := New(title, note, "", rowsWidth, rowsTop+rowHeight*len(rows)+28, left, rowsWidth-rowValueRoom, rowsTop, float64(rowsTop+rowHeight*len(rows)), 0, 0, len(rows), nil)
	c.Wide, c.PlainTips, c.TipMain, c.Legend = true, true, 2, parts
	xAt := func(v float64) float64 { return Round(c.Left + (v-low)/(high-low)*(c.Right-c.Left)) }
	for i := range int(math.Round((high-low)/step)) + 1 {
		v := low + float64(i)*step
		c.Labels = append(c.Labels, Label{xAt(v), c.Bottom + 17, axis(v)})
	}
	for i, r := range rows {
		y := float64(rowsTop + rowHeight*i + rowHeight/2)
		start, end := xAt(r.From), xAt(r.To)
		mark := Interval{Name: shortenTo(r.Name, rowNameLength), Icon: r.Icon, Low: min(start, end), Mid: end, High: max(start, end), Y: y, LabelX: c.AxisX(),
			Value: r.Text, ValueX: max(start, end) + 10}
		if len(parts) > 1 {
			mark.Color, mark.Start, mark.StartColor = parts[0].Color, start, parts[1].Color
			if room := textWidth(r.Text) * 1.1; end < start && end-10-room > c.Left {
				mark.ValueX, mark.ValueLeft = end-10, true
			}
		}
		c.Intervals = append(c.Intervals, mark)
		c.Bands[i] = Band{Width: rowsWidth, Middle: end, HitY: y - rowHeight/2, HitHeight: rowHeight, LinkIcon: r.Icon, Path: r.Path, Text: r.Name + ": " + r.Text}
		c.SetTip(i, y-10, 8, slices.Concat([]string{r.Name, r.Text}, r.Tip)...)
		c.Rows = append(c.Rows, append([]string{r.Name, r.Text}, r.Row...))
	}
	return c
}
