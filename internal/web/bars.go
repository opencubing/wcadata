package web

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

// SVG units. The names under the bars are turned 45 degrees.
const (
	barMinSlot    = 48
	barMinPlot    = 880
	barMaxWidth   = 56
	barPlotLeft   = 8
	barPlotTop    = 24
	barPlotBottom = 202
	barNameLength = 20 // characters
	barNameTop    = 16
	barIcon       = 24
	barNameHeight = 5.4 // of each character, once turned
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
	highest, lowest, longest := 0.0, 0.0, 0
	for _, b := range bars {
		highest = max(highest, b.Value)
		lowest = min(lowest, b.Value)
		longest = max(longest, len([]rune(shorten(b.Name))))
	}
	top := axisTop(highest, step)
	bottom := -axisTop(-lowest, step)
	if lowest == 0 {
		bottom = 0
	} else if highest == 0 {
		top = 0
	}
	nameTop := barNameTop
	if slices.ContainsFunc(bars, func(b bar) bool { return b.Icon != "" }) {
		nameTop += barIcon + 4
	}
	slot := max(barMinSlot, barMinPlot/float64(len(bars)))
	left := float64(barPlotLeft)
	for i, b := range bars {
		nameWidth := barNameHeight * float64(utf8.RuneCountInString(shorten(b.Name)))
		left = max(left, math.Ceil(nameWidth-(float64(i)+.5)*slot)+6)
	}
	width := int(left+slot*float64(len(bars))) + 6
	c := &chart{
		Title: title, Note: note, Wide: true, TipMain: 2,
		Width: width, Height: barPlotBottom + nameTop + 18 + int(barNameHeight*float64(longest)),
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
		} else if n := int(b.Value); text == locale.FormatCount(n) {
			text = c.barCountText(n, barLabelSlots*slot)
		}
		c.addBarValue(i, y, zero, text)
		c.Names = append(c.Names, label{middle + 5, c.Bottom + float64(nameTop), shorten(b.Name)})
		c.setTip(i, y-6, columnWidth/2, append([]string{b.Name, b.Text}, b.Tip...)...)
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
	c.Grid = append(c.Grid, gridLine{Y: zero, Zero: true})
	for i := 1; i <= intervals-above; i++ {
		y := zero + (c.Bottom-zero)*float64(i)/float64(intervals-above)
		c.Grid = append(c.Grid, gridLine{Y: round(y)})
	}
}

func (c *chart) barLabelWidth(text string) float64 {
	width := 5.8
	if c.Wide {
		width = 7
	}
	return width * float64(utf8.RuneCountInString(text))
}

func (c *chart) barCountText(n int, width float64) string {
	text := locale.FormatCount(n)
	if n < 1000 || c.barLabelWidth(text) <= width {
		return text
	}
	scale, suffix := 1000.0, "K"
	if n >= 1_000_000 {
		scale, suffix = 1_000_000, "M"
	}
	value := float64(n) / scale
	text = strings.TrimSuffix(fmt.Sprintf("%.1f", value), ".0") + suffix
	if c.barLabelWidth(text) > width {
		text = fmt.Sprintf("%.0f%s", value, suffix)
	}
	return text
}

const (
	barLabelHeight = 12
	barLabelSlots  = 1.3 // a label can be this much wider than the slot of its bar, if it touches no other
)

func (c *chart) addBarValue(slot int, end, zero float64, text string) {
	b := c.Bands[slot]
	textWidth := c.barLabelWidth(text)
	if c.Wide && textWidth > barLabelSlots*b.Width {
		return
	}
	x := round(max(textWidth/2, min(b.Middle, float64(c.Width)-textWidth/2)))
	y := end - 6
	if end > zero {
		y = end + barLabelHeight + 2
	}
	for _, v := range c.Values {
		if math.Abs(v.Y-y) < barLabelHeight && math.Abs(v.X-x) < (c.barLabelWidth(v.Text)+textWidth)/2+1 {
			return
		}
	}
	c.Values = append(c.Values, barValue{label: label{x, y, text}, Color: b.Color, Slot: slot})
}

func shorten(name string) string { return shortenTo(name, barNameLength) }

func shortenTo(name string, length int) string {
	runes := []rune(name)
	if len(runes) <= length {
		return name
	}
	return strings.TrimRight(string(runes[:length-1]), " ,") + "…"
}
