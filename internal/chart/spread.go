package chart

import (
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

const intervalIcon = 16

type Spread struct {
	Name, event    string
	Low, Mid, High float64
	Count          int
}

type Interval struct {
	Name, Icon     string
	Low, Mid, High float64
	Y, LabelX      float64

	Value             string // written at ValueX; empty when only the tooltip has it
	ValueX            float64
	ValueLeft         bool    // the text ends at ValueX
	Start             float64 // of the reference dot, when there is one
	Color, StartColor string
}

func (i Interval) IconX() float64 { return i.LabelX - intervalIcon }

func (i Interval) IconY() float64 { return i.Y - intervalIcon/2 }

func (i Interval) NameX() float64 {
	if i.Icon == "" {
		return i.LabelX
	}
	return i.IconX() - 6
}

func Summarize(name, event string, changes []float64) Spread {
	slices.Sort(changes)
	at := func(q float64) float64 {
		pos := q * float64(len(changes)-1)
		i := int(pos)
		return changes[i] + (pos-float64(i))*(changes[min(i+1, len(changes)-1)]-changes[i])
	}
	return Spread{name, event, at(.25), at(.5), at(.75), len(changes)}
}

type SpreadAxis struct {
	Axis      func(float64) string
	Raw, Text func(float64) string // for the CSV and for people
}

// Spreads draws the middle half and the median of each group, one under another.
func Spreads(l locale.Locale, title, note, color string, groups []Spread, low, high, step float64, axis SpreadAxis, counted string) *Chart {
	left := 165.0
	for _, g := range groups {
		left = max(left, textWidth(l.Text(g.Name))+intervalIcon+18)
	}
	c := New(title, note, color, 740, 82+25*len(groups), left, 718, 18, float64(34+25*len(groups)), 0, 0, len(groups), nil)
	c.Wide, c.PlainTips = true, true
	xAt := func(v float64) float64 { return Round(c.Left + (v-low)/(high-low)*(c.Right-c.Left)) }
	for v := low; v <= high+.0001; v += step {
		c.Labels = append(c.Labels, Label{xAt(v), c.Bottom + 17, axis.Axis(v)})
	}
	for i, g := range groups {
		y := float64(34 + 25*i)
		start, end, mid := xAt(g.Low), xAt(g.High), xAt(g.Mid)
		name := l.Text(g.Name)
		c.Intervals = append(c.Intervals, Interval{Name: name, Icon: g.event, Low: start, Mid: mid, High: end, Y: y, LabelX: c.AxisX()})
		c.Rows = append(c.Rows, []string{name, axis.Raw(g.Low), axis.Raw(g.Mid), axis.Raw(g.High), locale.FormatCount(g.Count)})
		tip := []string{name, l.Text("Median: %s", axis.Text(g.Mid)), l.Text("Middle half: %s to %s", axis.Text(g.Low), axis.Text(g.High)), l.Text(counted, l.Count(g.Count))}
		c.Bands[i] = Band{X: start - 7, Width: end - start + 14, Middle: mid, HitY: y - 8, HitHeight: 16, LinkIcon: g.event, Text: strings.Join(tip, ", ")}
		c.SetTip(i, y-10, 4, tip...)
	}
	return c
}
