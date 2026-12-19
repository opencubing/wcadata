package web

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Charts are drawn in these units, which are about one pixel on a card.
const (
	chartWidth  = 360
	chartHeight = 230
	plotLeft    = 36
	plotTop     = 12
	plotBottom  = chartHeight - 24

	tooltipWidth = 128
	tooltipLine  = 17 // height of a line of text
)

// chart is an SVG chart ready for the template, with the same data as a table.
type chart struct {
	Title, Note string
	ID, Name    string // anchor, and text of the link to it in the menu
	Color       string // class that sets the color
	Wide        bool   // scrolls sideways on small screens

	Width, Height int
	TipWidth      int
	Left, Right   float64 // edges of the plot
	Top, Bottom   float64
	Grid          []gridLine
	Labels        []label // of the horizontal axis
	Columns       []column
	Values        []label // on each column
	Names         []label // under each column, turned
	Legend        []legend
	Lines         []line
	Cap           *label // value of the tallest column
	Bands         []band

	Head []string
	Rows [][]string
	More *link // a page with more of the same, or nil
}

type gridLine struct {
	Y, TextY float64
	Text     string
}

type column struct {
	Path  string
	Color string // empty for the color of the chart
}

type legend struct{ Color, Name string }

type label struct {
	X, Y float64
	Text string
}

type line struct {
	Name, Value    string
	Path           string
	X, Y           float64 // last point
	LabelX, LabelY float64
}

// band is a vertical strip of the plot that shows its values when pointed at.
type band struct {
	X, Width, Middle float64
	TipX, TipHeight  float64
	Tip              []label
	Points           []point // of the lines, in the same order
}

type point struct {
	Line int
	Y    float64
}

// newChart sets up the plot for values from 0 to highest, divided into bands.
func newChart(title, note, color string, right, highest, step float64, bands int, axis func(float64) string) *chart {
	c := &chart{
		Title: title, Note: note, Color: color,
		Width: chartWidth, Height: chartHeight, TipWidth: tooltipWidth,
		Left: plotLeft, Right: right, Top: plotTop, Bottom: plotBottom,
	}
	top := axisTop(highest, step)
	for v := 0.0; v <= top; v += step {
		y := c.y(v, top)
		c.Grid = append(c.Grid, gridLine{Y: y, TextY: y + 4, Text: axis(v)})
	}
	width := (c.Right - c.Left) / float64(bands)
	for i := range bands {
		x := c.Left + float64(i)*width
		c.Bands = append(c.Bands, band{X: round(x), Width: round(width), Middle: round(x + width/2)})
	}
	return c
}

// AxisX returns where the text of the vertical axis ends.
func (c *chart) AxisX() float64 { return c.Left - 6 }

// PlotHeight returns the height of the plot.
func (c *chart) PlotHeight() float64 { return c.Bottom - c.Top }

// y returns the height at which a value is drawn.
func (c *chart) y(value, top float64) float64 {
	return round(c.Bottom - value/top*(c.Bottom-c.Top))
}

// axisTop returns where an axis ends. It is never zero.
func axisTop(highest, step float64) float64 { return max(1, math.Ceil(highest/step)) * step }

// axisStep returns a round step that divides an axis in at most five parts.
func axisStep(highest float64) float64 {
	if highest <= 0 {
		return 1
	}
	unit := math.Pow(10, math.Floor(math.Log10(highest/5)))
	for _, m := range []float64{1, 2, 5} {
		if highest/(m*unit) <= 5 {
			return m * unit
		}
	}
	return 10 * unit
}

// setTip fills the tooltip of a band. The first text is the main one.
func (c *chart) setTip(i int, texts ...string) {
	b := &c.Bands[i]
	// Beside the band, on the side with more room.
	b.TipX = b.Middle + 8
	if b.Middle > float64(c.Width)/2 {
		b.TipX = b.Middle - 8 - float64(c.TipWidth)
	}
	b.TipX = round(b.TipX)
	b.TipHeight = float64(len(texts)*tooltipLine + 10)
	for j, text := range texts {
		b.Tip = append(b.Tip, label{b.TipX + 9, c.Top + float64((j+1)*tooltipLine), text})
	}
}

// capDigit is the width of a digit over a column, rounded up.
const capDigit = 8

// columnChart draws one column per value. Each has a name for its tooltip.
func columnChart(title, note, color string, names []string, values []int, unit string) *chart {
	highest := 0
	for i, v := range values {
		if v > values[highest] {
			highest = i
		}
	}
	step := max(1, axisStep(float64(values[highest])))
	top := axisTop(float64(values[highest]), step)
	c := newChart(title, note, color, chartWidth-4, top, step, len(values), func(v float64) string { return compact(int(v)) })
	for i, v := range values {
		b := c.Bands[i]
		c.Columns = append(c.Columns, column{Path: columnPath(b.Middle, min(b.Width-2, 24), c.y(float64(v), top), c.Bottom)})
		c.setTip(i, formatCount(v), names[i])
		c.Rows = append(c.Rows, []string{names[i], formatCount(v)})
	}
	text := formatCount(values[highest])
	// Over the last column it moves to the left to fit.
	middle := min(c.Bands[highest].Middle, chartWidth-float64(len(text))*capDigit/2)
	c.Cap = &label{middle, c.y(float64(values[highest]), top) - 5, text}
	c.Head = []string{"", unit}
	return c
}

// columnPath draws a column with round corners at the top.
func columnPath(middle, width, top, bottom float64) string {
	r := min(4, width/2, bottom-top)
	left, right := middle-width/2, middle+width/2
	return fmt.Sprintf("M%g %gV%gQ%g %g %g %gH%gQ%g %g %g %gV%gZ", round(left), bottom, round(top+r),
		round(left), top, round(left+r), top, round(right-r), round(right), top, round(right), round(top+r), bottom)
}

// series is a line of values, where 0 means that there is none.
type series struct {
	name   string
	values []float64
}

// lineChart draws series that share the horizontal axis. Their names need room at
// the right of the plot.
func lineChart(title, note, color string, names []string, all []series, scale scale) *chart {
	highest := 0.0
	for _, s := range all {
		for _, v := range s.values {
			highest = max(highest, v)
		}
	}
	format, step := scale.text, scale.step(highest)
	top := axisTop(highest, step)
	c := newChart(title, note, color, chartWidth-86, top, step, len(names), scale.axis)
	c.Head = []string{""}
	for i, s := range all {
		var path strings.Builder
		l := line{Name: s.name}
		command := "M"
		for j, v := range s.values {
			if v == 0 {
				command = "M"
				continue
			}
			l.X, l.Y, l.Value = c.Bands[j].Middle, c.y(v, top), format(v)
			fmt.Fprintf(&path, "%s%g %g", command, l.X, l.Y)
			command = "L"
			c.Bands[j].Points = append(c.Bands[j].Points, point{i, l.Y})
		}
		l.Path, l.LabelX, l.LabelY = path.String(), l.X+9, l.Y
		c.Lines = append(c.Lines, l)
		c.Head = append(c.Head, s.name)
	}
	c.spreadLabels()
	for j, name := range names {
		tip, row := []string{name}, []string{name}
		for _, s := range all {
			text := "none"
			if s.values[j] != 0 {
				text = format(s.values[j])
				tip = append(tip, text+"  "+s.name)
			}
			row = append(row, text)
		}
		c.setTip(j, tip...)
		c.Rows = append(c.Rows, row)
	}
	return c
}

// spreadLabels moves the names of lines that end too close to each other.
func (c *chart) spreadLabels() {
	const apart = 15
	order := make([]*line, len(c.Lines))
	for i := range c.Lines {
		order[i] = &c.Lines[i]
	}
	// From the bottom up, so that none goes under the axis.
	slices.SortFunc(order, func(a, b *line) int { return cmp.Compare(b.Y, a.Y) })
	for i, l := range order {
		if i > 0 {
			l.LabelY = min(l.LabelY, order[i-1].LabelY-apart)
		}
	}
}

// compact writes a round number for an axis.
func compact(n int) string {
	if n >= 10_000 {
		return strconv.FormatFloat(float64(n)/1000, 'f', -1, 64) + "K"
	}
	return formatCount(n)
}

// round keeps one decimal, which is enough for a drawing and keeps pages small.
func round(v float64) float64 { return math.Round(v*10) / 10 }

// formatCount writes a number with thousands separators.
func formatCount(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
