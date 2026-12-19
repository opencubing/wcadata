package web

import (
	"slices"
	"strings"
)

// SVG units. The names under the bars are turned 45 degrees.
const (
	barMinSlot    = 48
	barMinPlot    = 880
	barMaxWidth   = 56
	barPlotLeft   = 86
	barPlotTop    = 24
	barPlotBottom = 280
	barNameLength = 20 // characters
	barNameTop    = 16
	barIcon       = 24
	barNameHeight = 5.4 // of each character, once turned
	barTipWidth   = 210
	barTipLetter  = 8 // width of a bold character, with room for wider scripts
)

type bar struct {
	Name  string
	Value float64
	Text  string
	Tip   []string
	Row   []string
	Icon  string // in icons-3.svg: an event, or a country in lower case
	Color string
	Path  string
	Faint bool
}

func barChart(title, note string, bars []bar, step float64, axis func(float64) string) *chart {
	highest, longest, widest := 0.0, 0, 0
	for _, b := range bars {
		highest = max(highest, b.Value)
		longest = max(longest, len([]rune(shorten(b.Name))))
		widest = max(widest, len([]rune(b.Name)))
	}
	top := axisTop(highest, step)
	nameTop, tipWidth := barNameTop, max(barTipWidth, 24+barTipLetter*widest)
	if slices.ContainsFunc(bars, func(b bar) bool { return b.Icon != "" }) {
		nameTop, tipWidth = nameTop+barIcon+4, tipWidth+barIcon
	}
	slot := max(barMinSlot, barMinPlot/float64(len(bars)))
	width := barPlotLeft + int(slot*float64(len(bars))) + 6
	c := &chart{
		Title: title, Note: note, Wide: true,
		Width: width, Height: barPlotBottom + nameTop + 18 + int(barNameHeight*float64(longest)), TipWidth: tipWidth,
		Left: barPlotLeft, Right: float64(width - 4), Top: barPlotTop, Bottom: barPlotBottom,
	}
	for v := 0.0; v <= top; v += step {
		y := c.y(v, top)
		c.Grid = append(c.Grid, gridLine{Y: y, TextY: y + 4, Text: axis(v)})
	}
	for i, b := range bars {
		x := c.Left + float64(i)*slot
		c.Bands = append(c.Bands, band{
			X: round(x), Width: round(slot), Middle: round(x + slot/2),
			Icon: b.Icon, IconX: round(x + slot/2 - barIcon/2), Color: b.Color, Path: b.Path, Text: b.Name + ": " + b.Text,
		})
		middle, y := c.Bands[i].Middle, c.y(b.Value, top)
		columnWidth := min(slot*0.68, barMaxWidth)
		c.Columns = append(c.Columns, column{columnPath(middle, columnWidth, y, c.Bottom), b.Color, b.Faint})
		c.Values = append(c.Values, label{middle, y - 6, b.Text})
		c.Names = append(c.Names, label{middle + 5, c.Bottom + float64(nameTop), shorten(b.Name)})
		c.setBarTip(i, b, columnWidth, y)
		c.Rows = append(c.Rows, append([]string{b.Name, b.Text}, b.Row...))
	}
	return c
}

func (c *chart) setBarTip(i int, b bar, columnWidth, y float64) {
	const padding, nameLine, valueLine, firstLine = 12, 22, 46, 66
	t := &c.Bands[i]
	t.TipHeight = float64(firstLine + (len(b.Tip)-1)*tooltipLine + 10)
	t.TipY = round(max(c.Top, min(y-6, c.Bottom-t.TipHeight)))
	t.TipX = t.Middle + columnWidth/2 + 8
	if t.Middle > float64(c.Width)/2 {
		t.TipX = t.Middle - columnWidth/2 - 8 - float64(c.TipWidth)
	}
	t.TipX = round(t.TipX)
	x := t.TipX + padding
	nameX := x
	if b.Icon != "" {
		nameX += 20
	}
	t.Tip = []label{{nameX, t.TipY + nameLine, b.Name}, {x, t.TipY + valueLine, b.Text}}
	for j, text := range b.Tip {
		t.Tip = append(t.Tip, label{x, t.TipY + float64(firstLine+j*tooltipLine), text})
	}
}

func shorten(name string) string {
	runes := []rune(name)
	if len(runes) <= barNameLength {
		return name
	}
	return strings.TrimRight(string(runes[:barNameLength-1]), " ,") + "…"
}
