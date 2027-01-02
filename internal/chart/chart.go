// Package chart draws the charts of the site. It works out the geometry; templates and images print it.
package chart

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

const WideWidth = 880

// SVG units, about one pixel on a card.
const (
	CardWidth   = 360
	CardHeight  = 180
	plotLeft    = 38
	plotTop     = 18
	plotBottom  = CardHeight - 24
	ColumnInset = 6
	WideHeight  = 244

	tooltipLine    = 15
	tooltipMain    = 22
	tooltipKey     = 13
	tooltipPadding = 9
	tooltipGap     = 6
)

type Chart struct {
	Title, Note string
	Subject     Subject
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
	Range       *Range
	Quadrant    *quadrant
	Position    *Position

	Width, Height int
	Left, Right   float64
	Top, Bottom   float64
	Grid          []GridLine
	Labels        []Label
	Columns       []Column
	Values        []BarValue
	Names         []Label
	Legend        []Legend
	Lines         []Line
	Dots          []dot
	Intervals     []Interval
	Blocks        []Block
	Bands         []Band
	Heat          [][]HeatCell
	HeatHeaders   []HeatHeading

	Head []string
	Rows [][]string
	More *Link

	Localized func(locale.Locale) *Chart
	Forget    func() // drops the rows that only the CSV has, once it is made
}

// Link leads to where the chart comes from or continues.
type Link struct{ Path, Text string }

// Subject is what all the chart is about: a country, continent or event in Name,
// or a competitor, whose name is never translated, and one of their events.
type Subject struct{ Icon, Name, Person, Event string }

type GridLine struct {
	Y, TextY float64
	Text     string
	Zero     bool
}

type quadrant struct {
	X, Y  float64
	Label string
}

type Column struct {
	Path  string
	Color string
	Faint bool
}

type Legend struct{ Color, Name string }

type Label struct {
	X, Y float64
	Text string
}

type BarValue struct {
	Label
	Color string
	Slot  int
}

type Line struct {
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

type Band struct {
	X, Width, Middle    float64
	HitY, HitHeight     float64
	TipX, TipY          float64
	TipWidth, TipHeight float64
	Tip                 []Label
	TipGroups           []string
	Points              []Point
	MarkerX             float64

	Icon        string
	IconX       float64
	LinkIcon    string
	Color, Path string
	Text        string
	Focus       bool
}

type Point struct {
	Line  int
	Y     float64
	Color string
}

func New(title, note, color string, width, height int, left, right, top, bottom, highest, step float64, bands int, axis func(float64) string) *Chart {
	c := &Chart{
		Title: title, Note: note, Color: color,
		Width: width, Height: height,
		Left: left, Right: right, Top: top, Bottom: bottom,
	}
	if axis != nil {
		topValue := AxisTop(highest, step)
		for v := 0.0; v <= topValue; v += step {
			y := c.Y(v, topValue)
			c.Grid = append(c.Grid, GridLine{Y: y, TextY: y + 4, Text: axis(v), Zero: v == 0})
		}
	}
	slot := (c.Right - c.Left) / float64(bands)
	for i := range bands {
		x := c.Left + float64(i)*slot
		c.Bands = append(c.Bands, Band{X: Round(x), Width: Round(slot), Middle: Round(x + slot/2)})
	}
	return c
}

func (c *Chart) AxisX() float64 { return c.Left - 6 }

func (d dot) TagX() float64 {
	if d.TagLeft {
		return d.X - 11
	}
	return d.X + 11
}

func (d dot) TagY() float64 { return d.Y + 18 }

func (c *Chart) AxisMiddle() float64 { return (c.Left + c.Right) / 2 }

// The end of a line and its points are stickers of the cube, squares centered on the value.
const stickerHalf = 4.5

func (l Line) StickerX() float64 { return Round(l.X - stickerHalf) }

func (l Line) StickerY() float64 { return Round(l.Y - stickerHalf) }

func (b Band) StickerX() float64 { return Round(b.PointX() - stickerHalf) }

func (p Point) StickerY() float64 { return Round(p.Y - stickerHalf) }

func (c *Chart) XNameY() float64 { return float64(c.Height) - 4 }

func (c *Chart) IconY() float64 { return c.Bottom + 8 }

func (c *Chart) Interactive() bool {
	return len(c.Dots) != 0 || len(c.Lines) != 0 || slices.ContainsFunc(c.Bands, func(b Band) bool { return b.Path != "" || b.Focus })
}

func (b Band) TipGroup(i int) string {
	if i < len(b.TipGroups) {
		return b.TipGroups[i]
	}
	return ""
}

func (c *Chart) MainTip(i int) bool { return i == c.TipMain-1 }

// Yearly says if the last entry is the latest year, which a phone shows first.
func (c *Chart) Yearly() bool {
	if len(c.Rows) == 0 {
		return false
	}
	year, _, _ := strings.Cut(c.Rows[len(c.Rows)-1][0], "-")
	n, err := strconv.Atoi(year)
	return err == nil && n > 2000 && n < 2100
}

func (b Band) AccessibleText() string {
	if b.Text != "" {
		return b.Text
	}
	text := make([]string, 0, len(b.Tip))
	for _, item := range b.Tip {
		text = append(text, item.Text)
	}
	return strings.Join(text, ", ")
}

func (b Band) PointX() float64 {
	if b.MarkerX != 0 {
		return b.MarkerX
	}
	return b.Middle
}

func (c *Chart) PlotHeight() float64 { return c.Bottom - c.Top }

func (c *Chart) Y(value, top float64) float64 {
	return Round(c.Bottom - value/top*(c.Bottom-c.Top))
}

func (c *Chart) SetTip(i int, y, offset float64, texts ...string) {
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
	b.TipX = Round(max(2, min(b.TipX, float64(c.Width)-2-b.TipWidth)))
	b.TipY = Round(max(c.Top, min(y, c.Bottom-b.TipHeight)))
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
		b.Tip = append(b.Tip, Label{x, y, text})
	}
}

// ZeroPercent also knows how other languages write it, such as "0 %" and "%0".
func (t Label) ZeroPercent() bool { return strings.Trim(t.Text, "%\u00a0\u202f ") == "0" }

func (t Label) KeyX() float64 { return t.X - tooltipKey }

func (t Label) KeyY() float64 { return t.Y - 8 }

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

// One decimal keeps the pages small.
func Round(v float64) float64 { return math.Round(v*10) / 10 }

type YearSpan struct{ First, Last int }

func (s YearSpan) Key() string {
	return fmt.Sprintf("%d-%d", s.First, s.Last)
}

type Range struct {
	YearSpan
	Event   string
	Presets []int
}
