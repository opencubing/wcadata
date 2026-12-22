package web

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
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
	return localizedChart(func(l locale) *chart {
		return l.finalSpread(events, widest, low, high, step)
	})
}

func (l locale) finalSpread(events []finalSpread, widest finalSpread, low, high, step float64) *chart {
	c := newSizedChart("How much can a finalist's pace change?",
		l.text("The dot is the median change in average time from first round to final; the line covers the middle half of matched results. Left of zero means faster. Only valid averages by the same person at the same competition count. Shows up to eight events with the most pairs, at least 100 each."),
		"orange", 740, 82+25*len(events), 165, 718, 18, float64(34+25*len(events)), 0, 0, len(events), nil)
	c.ID, c.Wide, c.PlainTips = "finals-pace", true, true
	c.Head = l.labels("Event", "25th percentile", "Median time change", "75th percentile", "Paired results")
	c.XName = "Change in average time"
	xAt := func(v float64) float64 { return round(c.Left + (v-low)/(high-low)*(c.Right-c.Left)) }
	for v := low; v <= high+.0001; v += step {
		c.Labels = append(c.Labels, label{xAt(v), c.Bottom + 17, l.percentText(fmt.Sprintf("%g%%", v))})
	}
	asPercent := func(v float64) string {
		if math.Abs(v) < .05 {
			return "0.0%"
		}
		return fmt.Sprintf("%+.1f%%", v)
	}
	for i, e := range events {
		y := float64(34 + 25*i)
		start, end, mid := xAt(e.low), xAt(e.high), xAt(e.mid)
		name := l.text(e.name)
		c.Intervals = append(c.Intervals, interval{Name: name, Icon: e.event, Low: start, Mid: mid, High: end, Y: y, LabelX: c.AxisX()})
		row := []string{name, asPercent(e.low), asPercent(e.mid), asPercent(e.high), formatCount(e.count)}
		c.Rows = append(c.Rows, row)
		tip := []string{name, l.text("Median: %s", l.percentText(row[2])), l.text("Middle half: %s to %s", l.percentText(row[1]), l.percentText(row[3])), l.text("%s pairs", l.count(e.count))}
		c.Bands[i] = band{X: start - 7, Width: end - start + 14, Middle: mid, HitY: y - 8, HitHeight: 16, LinkIcon: e.event, Text: strings.Join(tip, ", ")}
		c.setTip(i, y-10, 4, tip...)
	}
	c.Observation = l.text("%s had the widest middle half among the events shown: %s to %s, around a median of %s (%s pairs). This describes results, not the effect of pressure.",
		l.text(widest.name), l.percentText(asPercent(widest.low)), l.percentText(asPercent(widest.high)), l.percentText(asPercent(widest.mid)), l.count(widest.count))
	return c
}
