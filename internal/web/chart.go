package web

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// SVG units, about one pixel on a card.
const (
	chartWidth  = 360
	chartHeight = 180
	plotLeft    = 38
	plotTop     = 18
	plotBottom  = chartHeight - 24
	columnInset = 6
	wideHeight  = 244

	tooltipLine    = 15
	tooltipMain    = 22
	tooltipKey     = 13
	tooltipPadding = 9
	tooltipGap     = 6
)

type chart struct {
	Title, Note string
	Subject     subject
	Observation string
	ID, Name    string
	IndexLabel  string
	Kind        string // type of result, after the title
	CSVPath     string
	Color       string
	XName       string
	Wide        bool
	Subheading  bool
	PlainTips   bool
	TipMain     int // the line of the tooltips with the main value, from 1; 0 if there is none
	Range       *rangeControl
	Quadrant    *quadrant
	Position    *plotPosition

	Width, Height int
	Left, Right   float64
	Top, Bottom   float64
	Grid          []gridLine
	Labels        []label
	Columns       []column
	Values        []barValue
	Names         []label
	Legend        []legend
	Lines         []line
	Dots          []dot
	Intervals     []interval
	Blocks        []block
	Bands         []band
	Heat          [][]heatCell
	HeatHeaders   []heatHeading

	Head []string
	Rows [][]string
	More *link

	localized func(locale) *chart
	forget    func() // drops the rows that only the CSV has, once it is made
}

// subject is what all the chart is about: a country, continent or event in Name,
// or a competitor, whose name is never translated, and one of their events.
type subject struct{ Icon, Name, Person, Event string }

type gridLine struct {
	Y, TextY float64
	Text     string
	Zero     bool
}

type quadrant struct {
	X, Y  float64
	Label string
}

type column struct {
	Path  string
	Color string
	Faint bool
}

type legend struct{ Color, Name string }

type label struct {
	X, Y float64
	Text string
}

type barValue struct {
	label
	Color string
	Slot  int
}

type line struct {
	Name, Value    string
	Label          string // the name beside the value; empty when the title says it
	Path, Color    string
	X, Y           float64
	LabelX, LabelY float64
}

type dot struct {
	X, Y, R float64
	Class   string
	Tag     string
	TagLeft bool
}

type band struct {
	X, Width, Middle    float64
	HitY, HitHeight     float64
	TipX, TipY          float64
	TipWidth, TipHeight float64
	Tip                 []label
	TipGroups           []string
	Points              []point
	MarkerX             float64

	Icon        string
	IconX       float64
	LinkIcon    string
	Color, Path string
	Text        string
	Focus       bool
}

type point struct {
	Line  int
	Y     float64
	Color string
}

func newSizedChart(title, note, color string, width, height int, left, right, top, bottom, highest, step float64, bands int, axis func(float64) string) *chart {
	c := &chart{
		Title: title, Note: note, Color: color,
		Width: width, Height: height,
		Left: left, Right: right, Top: top, Bottom: bottom,
	}
	if axis != nil {
		topValue := axisTop(highest, step)
		for v := 0.0; v <= topValue; v += step {
			y := c.y(v, topValue)
			c.Grid = append(c.Grid, gridLine{Y: y, TextY: y + 4, Text: axis(v), Zero: v == 0})
		}
	}
	slot := (c.Right - c.Left) / float64(bands)
	for i := range bands {
		x := c.Left + float64(i)*slot
		c.Bands = append(c.Bands, band{X: round(x), Width: round(slot), Middle: round(x + slot/2)})
	}
	return c
}

func (c *chart) AxisX() float64 { return c.Left - 6 }

func (d dot) TagX() float64 {
	if d.TagLeft {
		return d.X - 11
	}
	return d.X + 11
}

func (d dot) TagY() float64 { return d.Y + 18 }

func (c *chart) AxisMiddle() float64 { return (c.Left + c.Right) / 2 }

// The end of a line and its points are stickers of the cube, squares centered on the value.
const stickerHalf = 4.5

func (l line) StickerX() float64 { return round(l.X - stickerHalf) }

func (l line) StickerY() float64 { return round(l.Y - stickerHalf) }

func (b band) StickerX() float64 { return round(b.PointX() - stickerHalf) }

func (p point) StickerY() float64 { return round(p.Y - stickerHalf) }

func (c *chart) XNameY() float64 { return float64(c.Height) - 4 }

func (c *chart) IconY() float64 { return c.Bottom + 8 }

func (c *chart) Interactive() bool {
	return len(c.Dots) != 0 || len(c.Lines) != 0 || slices.ContainsFunc(c.Bands, func(b band) bool { return b.Path != "" || b.Focus })
}

func (b band) TipGroup(i int) string {
	if i < len(b.TipGroups) {
		return b.TipGroups[i]
	}
	return ""
}

func (c *chart) MainTip(i int) bool { return i == c.TipMain-1 }

// Yearly says if the last entry is the latest year, which a phone shows first.
func (c *chart) Yearly() bool {
	if len(c.Rows) == 0 {
		return false
	}
	year, _, _ := strings.Cut(c.Rows[len(c.Rows)-1][0], "-")
	n, err := strconv.Atoi(year)
	return err == nil && n > 2000 && n < 2100
}

func (b band) AccessibleText() string {
	if b.Text != "" {
		return b.Text
	}
	text := make([]string, 0, len(b.Tip))
	for _, item := range b.Tip {
		text = append(text, item.Text)
	}
	return strings.Join(text, ", ")
}

func (b band) PointX() float64 {
	if b.MarkerX != 0 {
		return b.MarkerX
	}
	return b.Middle
}

func (c *chart) PlotHeight() float64 { return c.Bottom - c.Top }

func (c *chart) y(value, top float64) float64 {
	return round(c.Bottom - value/top*(c.Bottom-c.Top))
}

func axisTop(highest, step float64) float64 { return max(1, math.Ceil(highest/step)) * step }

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

func (c *chart) setTip(i int, y, offset float64, texts ...string) {
	b := &c.Bands[i]
	iconSpace := 0.0
	if b.Icon != "" {
		iconSpace = 15
	}
	b.TipWidth = 0
	for j, text := range texts {
		width := textWidth(text)
		if j == c.TipMain-1 {
			width *= 1.65
		}
		if j < len(b.TipGroups) && b.TipGroups[j] != "" {
			width += tooltipKey
		}
		if j == 0 {
			width += iconSpace
		}
		b.TipWidth = max(b.TipWidth, width+2*tooltipPadding)
	}
	b.TipHeight = float64(len(texts)*tooltipLine + 2*tooltipPadding - 3)
	if c.TipMain > 0 {
		b.TipHeight += tooltipMain - tooltipLine
	}
	b.TipX = b.Middle + offset + tooltipGap
	left := b.Middle - offset - tooltipGap - b.TipWidth
	if b.TipX+b.TipWidth > float64(c.Width)-2 && left >= 2 {
		b.TipX = left
	}
	b.TipX = round(max(2, min(b.TipX, float64(c.Width)-2-b.TipWidth)))
	b.TipY = round(max(c.Top, min(y, c.Bottom-b.TipHeight)))
	b.Tip = b.Tip[:0]
	y = b.TipY + tooltipPadding - 4
	for j, text := range texts {
		if j == c.TipMain-1 {
			y += tooltipMain
		} else {
			y += tooltipLine
		}
		x := b.TipX + tooltipPadding
		if j == 0 {
			x += iconSpace
		}
		if j < len(b.TipGroups) && b.TipGroups[j] != "" {
			x += tooltipKey
		}
		b.Tip = append(b.Tip, label{x, y, text})
	}
}

// ZeroPercent also knows how other languages write it, such as "0 %" and "%0".
func (t label) ZeroPercent() bool { return strings.Trim(t.Text, "%\u00a0\u202f ") == "0" }

func (t label) KeyX() float64 { return t.X - tooltipKey }

func (t label) KeyY() float64 { return t.Y - 8 }

// textWidth estimates the width of a text at 11 px, erring on the wide side.
func textWidth(text string) float64 {
	width := 0.0
	for _, r := range text {
		switch {
		case r >= 0x2e80:
			width += 11
		case strings.ContainsRune("MWmw@%&", r):
			width += 10
		case strings.ContainsRune("ilI.,:'|! ", r):
			width += 4
		default:
			width += 7
		}
	}
	return width
}

func columnChart(title, note, color string, names []string, values []int, unit string) *chart {
	return (locale{Tag: "en"}).columnChart(title, note, color, names, values, unit)
}

func (l locale) columnChart(title, note, color string, names []string, values []int, unit string) *chart {
	highest := float64(slices.Max(values))
	top := axisTop(highest, max(1, axisStep(highest)))
	c := newSizedChart(title, note, color, chartWidth, chartHeight, columnInset, chartWidth-columnInset, plotTop, plotBottom, 0, 0, len(values), nil)
	c.TipMain = 1
	c.barGuides(c.Bottom)
	var labeled []int
	for i, v := range values {
		b := c.Bands[i]
		width, y := max(0, min(b.Width-2, 24)), c.y(float64(v), top)
		text := formatCount(v)
		c.Columns = append(c.Columns, column{Path: columnPath(b.Middle, width, y, c.Bottom)})
		if v > 0 {
			labeled = append(labeled, i)
		}
		c.setTip(i, c.Top, 0, l.count(v), names[i])
		c.Rows = append(c.Rows, []string{names[i], text})
	}
	slices.SortStableFunc(labeled, func(a, b int) int { return cmp.Compare(values[b], values[a]) })
	for _, i := range labeled {
		b := c.Bands[i]
		y := c.y(float64(values[i]), top)
		text := l.compactLabel(c.barCountText(values[i], 2.2*b.Width), values[i])
		// A label wider than its bar must not run over a taller neighbor.
		half := c.barLabelWidth(text) / 2
		if slices.ContainsFunc(labeled, func(j int) bool {
			other := c.Bands[j]
			return values[j] > values[i] && math.Abs(other.Middle-b.Middle) < half+min(other.Width-2, 24)/2+1 && c.y(float64(values[j]), top) < y-5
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
	return fmt.Sprintf("M%g %gV%gQ%g %g %g %gH%gQ%g %g %g %gV%gZ", round(left), bottom, round(top+r),
		round(left), top, round(left+r), top, round(right-r), round(right), top, round(right), round(top+r), bottom)
}

// A NaN means that there is no data, and the line stops there.
type series struct {
	name   string
	values []float64
}

func (c *chart) setSeriesRows(all []series, format func(float64) string) {
	for i, metric := range all {
		for j, value := range metric.values {
			if !math.IsNaN(value) {
				c.Rows[j][i+1] = format(value)
			}
		}
	}
}

func newSeries(name string, bands int) series {
	s := series{name, make([]float64, bands)}
	for i := range s.values {
		s.values[i] = math.NaN()
	}
	return s
}

func lineChart(title, note, color string, names []string, all []series, scale scale) *chart {
	return linesChart(title, note, color, names, all, scale, chartWidth, chartHeight, false)
}

func stepChart(title, note, color string, names []string, all []series, scale scale, width int) *chart {
	return linesChart(title, note, color, names, all, scale, width, wideHeight, true)
}

func linesChart(title, note, color string, names []string, all []series, scale scale, width, height int, stepped bool) *chart {
	highest := 0.0
	for _, s := range all {
		for _, v := range s.values {
			if !math.IsNaN(v) {
				highest = max(highest, v)
			}
		}
	}
	format, step := scale.text, scale.step(highest)
	top := axisTop(highest, step)
	labels, space := endLabels(all, format, float64(width)*.32)
	right := float64(width) - space
	c := newSizedChart(title, note, color, width, height, plotLeft, right, plotTop, float64(height-34), top, step, len(names), scale.axis)
	c.Head = []string{""}
	if len(all) == 1 {
		c.TipMain = 2
	}
	for i, s := range all {
		var path strings.Builder
		l := line{Name: s.name, Label: labels[i]}
		command := "M"
		for j, v := range s.values {
			if math.IsNaN(v) {
				command = "M"
				continue
			}
			l.X, l.Y, l.Value = c.Bands[j].Middle, c.y(v, top), format(v)
			if stepped && command == "L" {
				fmt.Fprintf(&path, "H%gV%g", l.X, l.Y)
			} else {
				fmt.Fprintf(&path, "%s%g %g", command, l.X, l.Y)
			}
			command = "L"
			c.Bands[j].Points = append(c.Bands[j].Points, point{Line: i, Y: l.Y})
		}
		l.Path, l.LabelX, l.LabelY = path.String(), l.X+lineLabelGap, l.Y
		c.Lines = append(c.Lines, l)
		c.Head = append(c.Head, s.name)
	}
	c.spreadLabels()
	for j, name := range names {
		tip, row := []string{name}, []string{name}
		groups := []string{""}
		for i, s := range all {
			text := "none"
			if !math.IsNaN(s.values[j]) {
				text = format(s.values[j])
				if len(all) == 1 {
					tip = append(tip, text, s.name)
				} else {
					tip = append(tip, text+"  "+s.name)
				}
				groups = append(groups, "series-"+strconv.Itoa(i))
			}
			row = append(row, text)
		}
		if len(all) > 1 {
			c.Bands[j].TipGroups = groups
		}
		c.setTip(j, c.Top, 0, tip...)
		c.Rows = append(c.Rows, row)
	}
	return c
}

// colorLines gives each line a color with a meaning, in place of the steps of one hue.
func (c *chart) colorLines(parts []legend) {
	c.Legend = parts
	for i := range c.Lines {
		c.Lines[i].Color = parts[i].Color
	}
	for i := range c.Bands {
		b := &c.Bands[i]
		for j := range b.Points {
			color := parts[b.Points[j].Line].Color
			b.Points[j].Color, b.TipGroups[j+1] = color, color
		}
	}
}

const lineLabelGap = 11

// endLabels returns the name to put after the last value of each line, and the space they all take.
// A single line needs no name, and a name that does not fit is cut: the tooltip has it complete.
func endLabels(all []series, format func(float64) string, limit float64) ([]string, float64) {
	labels, widest := make([]string, len(all)), 0.0
	for i, s := range all {
		value := 0.0
		for _, v := range s.values {
			if !math.IsNaN(v) {
				value = textWidth(format(v)) * 1.2
			}
		}
		if len(all) > 1 {
			name := []rune(s.name)
			for len(name) > 0 && value+.88*textWidth(string(name)) > limit {
				name = name[:len(name)-1]
			}
			labels[i] = string(name)
			if len(name) < len([]rune(s.name)) {
				labels[i] = strings.TrimRight(labels[i], " ,") + "…"
			}
		}
		widest = max(widest, value+.88*textWidth(labels[i]))
	}
	return labels, math.Ceil(widest) + lineLabelGap + 6
}

func (c *chart) spreadLabels() {
	const apart = 16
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

func compact(n int) string {
	if n >= 10_000 {
		return strconv.FormatFloat(float64(n)/1000, 'f', -1, 64) + "K"
	}
	return formatCount(n)
}

// One decimal keeps the pages small.
func round(v float64) float64 { return math.Round(v*10) / 10 }

func formatCount(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
