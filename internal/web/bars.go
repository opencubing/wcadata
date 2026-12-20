package web

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// SVG units. The names under the bars are turned 45 degrees.
const (
	barMinSlot    = 48
	barMinPlot    = 880
	barMaxWidth   = 56
	barPlotLeft   = 8
	barPlotTop    = 24
	barPlotBottom = 236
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
	Icon  string // in the icon sprite: an event, or a country in lower case
	Color string
	Path  string
	Faint bool
}

func barChart(title, note string, bars []bar, step float64) *chart {
	highest, lowest, longest, widest := 0.0, 0.0, 0, 0
	for _, b := range bars {
		highest = max(highest, b.Value)
		lowest = min(lowest, b.Value)
		longest = max(longest, len([]rune(shorten(b.Name))))
		widest = max(widest, len([]rune(b.Name)))
	}
	top := axisTop(highest, step)
	bottom := -axisTop(-lowest, step)
	if lowest == 0 {
		bottom = 0
	} else if highest == 0 {
		top = 0
	}
	nameTop, tipWidth := barNameTop, max(barTipWidth, 24+barTipLetter*widest)
	if slices.ContainsFunc(bars, func(b bar) bool { return b.Icon != "" }) {
		nameTop, tipWidth = nameTop+barIcon+4, tipWidth+barIcon
	}
	slot := max(barMinSlot, barMinPlot/float64(len(bars)))
	left := float64(barPlotLeft)
	for i, b := range bars {
		nameWidth := barNameHeight * float64(utf8.RuneCountInString(shorten(b.Name)))
		left = max(left, math.Ceil(nameWidth-(float64(i)+.5)*slot)+6)
	}
	width := int(left+slot*float64(len(bars))) + 6
	c := &chart{
		Title: title, Note: note, Wide: true,
		Width: width, Height: barPlotBottom + nameTop + 18 + int(barNameHeight*float64(longest)), TipWidth: tipWidth,
		Left: left, Right: float64(width - 4), Top: barPlotTop, Bottom: barPlotBottom,
	}
	yAt := func(v float64) float64 { return c.y(v-bottom, top-bottom) }
	zero := yAt(0)
	c.barGuides(zero)
	for i, b := range bars {
		x := c.Left + float64(i)*slot
		c.Bands = append(c.Bands, band{
			X: round(x), Width: round(slot), Middle: round(x + slot/2),
			Icon: b.Icon, IconX: round(x + slot/2 - barIcon/2), Color: b.Color, Path: b.Path, Text: b.Name + ": " + b.Text,
		})
		middle, y := c.Bands[i].Middle, yAt(b.Value)
		columnWidth := min(slot*0.68, barMaxWidth)
		c.Columns = append(c.Columns, column{columnPath(middle, columnWidth, min(y, zero), max(y, zero)), b.Color, b.Faint})
		text := b.Text
		if ratio, ok := strings.CutSuffix(text, " times"); ok {
			text = ratio + "\u00d7"
		} else if n := int(b.Value); n >= 1000 && text == formatCount(n) && math.Abs(y-zero) >= barLabelHeight+6 {
			short := c.barCountText(n, columnWidth-4)
			if c.barLabelWidth(short)+4 <= columnWidth {
				text = short
			}
		}
		c.addBarValue(c.Bands[i], columnWidth, y, zero, text)
		c.Names = append(c.Names, label{middle + 5, c.Bottom + float64(nameTop), shorten(b.Name)})
		c.setBarTip(i, b, columnWidth, y)
		c.Rows = append(c.Rows, append([]string{b.Name, b.Text}, b.Row...))
	}
	return c
}

func (c *chart) barGuides(zero float64) {
	const intervals = 3
	above := intervals
	switch zero {
	case c.Top:
		above = 0
	case c.Bottom:
	default:
		above = min(2, max(1, int(math.Round(intervals*(zero-c.Top)/c.PlotHeight()))))
	}
	for i := 0; i < above; i++ {
		y := c.Top + (zero-c.Top)*float64(i)/float64(above)
		c.Grid = append(c.Grid, gridLine{Y: round(y)})
	}
	c.Grid = append(c.Grid, gridLine{Y: zero})
	for i := 1; i <= intervals-above; i++ {
		y := zero + (c.Bottom-zero)*float64(i)/float64(intervals-above)
		c.Grid = append(c.Grid, gridLine{Y: round(y)})
	}
}

func (c *chart) barLabelWidth(text string) float64 {
	width := 5.5
	if c.Wide {
		width = 6.5
	}
	return width * float64(utf8.RuneCountInString(text))
}

func (c *chart) barCountText(n int, width float64) string {
	text := formatCount(n)
	if n < 1000 || c.barLabelWidth(text) <= width {
		return text
	}
	thousands := float64(n) / 1000
	text = strings.TrimSuffix(fmt.Sprintf("%.1f", thousands), ".0") + "K"
	if c.barLabelWidth(text) > width {
		text = fmt.Sprintf("%.0fK", thousands)
	}
	return text
}

const barLabelHeight = 12

func (c *chart) addBarValue(b band, width, end, zero float64, text string) {
	textWidth := c.barLabelWidth(text)
	if c.Wide && textWidth > b.Width || b.Middle-textWidth/2 < 0 || b.Middle+textWidth/2 > float64(c.Width) {
		return
	}
	y := end - 4
	inside := math.Abs(end-zero) >= barLabelHeight+6 && textWidth+4 <= width
	if inside {
		y = (end+zero)/2 + 3
	} else if end > zero {
		y = end + barLabelHeight + 2
	}
	if !c.Wide {
		for _, v := range c.Values {
			if math.Abs(v.Y-y) < barLabelHeight && math.Abs(v.X-b.Middle) < (c.barLabelWidth(v.Text)+textWidth)/2+2 {
				return
			}
		}
	}
	c.Values = append(c.Values, barValue{label: label{b.Middle, y, text}, Inside: inside, Color: b.Color})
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
