package web

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

const intervalIcon = 16

type finalSpread struct {
	name, event    string
	low, mid, high float64
	count          int
}

type interval struct {
	Name, Icon     string
	Low, Mid, High float64
	Y, LabelX      float64

	Value             string // written at ValueX; empty when only the tooltip has it
	ValueX            float64
	ValueLeft         bool    // the text ends at ValueX
	Start             float64 // of the reference dot, when there is one
	Color, StartColor string
}

func (i interval) IconX() float64 { return i.LabelX - intervalIcon }
func (i interval) IconY() float64 { return i.Y - intervalIcon/2 }

func (i interval) NameX() float64 {
	if i.Icon == "" {
		return i.LabelX
	}
	return i.IconX() - 6
}

func summarizeFinals(name, event string, changes []float64) finalSpread {
	slices.Sort(changes)
	at := func(q float64) float64 {
		pos := q * float64(len(changes)-1)
		i := int(pos)
		return changes[i] + (pos-float64(i))*(changes[min(i+1, len(changes)-1)]-changes[i])
	}
	return finalSpread{name, event, at(.25), at(.5), at(.75), len(changes)}
}

func finalSpreadChart(events []finalSpread) *chart {
	if len(events) == 0 {
		return nil
	}
	slices.SortStableFunc(events, func(a, b finalSpread) int { return cmp.Compare(b.count, a.count) })
	events = events[:min(len(events), 8)]
	low, high := 0.0, 0.0
	widest := events[0]
	for _, e := range events {
		low, high = min(low, e.low), max(high, e.high)
		if e.high-e.low > widest.high-widest.low {
			widest = e
		}
	}
	step := max(1, axisStep(high-low))
	low, high = math.Floor(low/step)*step, math.Ceil(high/step)*step
	if low == high {
		low, high = -step, step
	}
	return localizedChart(func(l locale.Locale) *chart {
		return localFinalSpread(l, events, widest, low, high, step)
	})
}

func localFinalSpread(l locale.Locale, events []finalSpread, widest finalSpread, low, high, step float64) *chart {
	c := spreadChart(l, "How much can a finalist's pace change?",
		l.Text("The dot is the median change in average time from first round to final; the line covers the middle half of matched results. Left of zero means faster. Only valid averages by the same person at the same competition count. Shows up to eight events with the most pairs, at least 100 each."),
		"orange", events, low, high, step, changeAxis(l), "%s pairs")
	c.ID, c.XName = "finals-pace", "Change in average time"
	c.Head = l.Labels("Event", "25th percentile", "Median time change", "75th percentile", "Paired results")
	c.Observation = l.Text("%s had the widest middle half among the events shown: %s to %s, around a median of %s (%s pairs). This describes results, not the effect of pressure.",
		l.Text(widest.name), l.PercentText(changeText(widest.low)), l.PercentText(changeText(widest.high)), l.PercentText(changeText(widest.mid)), l.Count(widest.count))
	return c
}

type spreadAxis struct {
	axis      func(float64) string
	raw, text func(float64) string // for the CSV and for people
}

func changeAxis(l locale.Locale) spreadAxis {
	return spreadAxis{
		axis: func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", v)) },
		raw:  changeText,
		text: func(v float64) string { return l.PercentText(changeText(v)) },
	}
}

func changeText(v float64) string {
	if math.Abs(v) < .05 {
		return "0.0%"
	}
	return fmt.Sprintf("%+.1f%%", v)
}

// spreadChart draws the middle half and the median of each group, one under another.
func spreadChart(l locale.Locale, title, note, color string, groups []finalSpread, low, high, step float64, axis spreadAxis, counted string) *chart {
	left := 165.0
	for _, g := range groups {
		left = max(left, textWidth(l.Text(g.name))+intervalIcon+18)
	}
	c := newSizedChart(title, note, color, 740, 82+25*len(groups), left, 718, 18, float64(34+25*len(groups)), 0, 0, len(groups), nil)
	c.Wide, c.PlainTips = true, true
	xAt := func(v float64) float64 { return round(c.Left + (v-low)/(high-low)*(c.Right-c.Left)) }
	for v := low; v <= high+.0001; v += step {
		c.Labels = append(c.Labels, label{xAt(v), c.Bottom + 17, axis.axis(v)})
	}
	for i, g := range groups {
		y := float64(34 + 25*i)
		start, end, mid := xAt(g.low), xAt(g.high), xAt(g.mid)
		name := l.Text(g.name)
		c.Intervals = append(c.Intervals, interval{Name: name, Icon: g.event, Low: start, Mid: mid, High: end, Y: y, LabelX: c.AxisX()})
		c.Rows = append(c.Rows, []string{name, axis.raw(g.low), axis.raw(g.mid), axis.raw(g.high), locale.FormatCount(g.count)})
		tip := []string{name, l.Text("Median: %s", axis.text(g.mid)), l.Text("Middle half: %s to %s", axis.text(g.low), axis.text(g.high)), l.Text(counted, l.Count(g.count))}
		c.Bands[i] = band{X: start - 7, Width: end - start + 14, Middle: mid, HitY: y - 8, HitHeight: 16, LinkIcon: g.event, Text: strings.Join(tip, ", ")}
		c.setTip(i, y-10, 4, tip...)
	}
	return c
}
