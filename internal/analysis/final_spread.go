package analysis

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

func finalSpreadChart(events []chart.Spread) *chart.Chart {
	if len(events) == 0 {
		return nil
	}
	slices.SortStableFunc(events, func(a, b chart.Spread) int { return cmp.Compare(b.Count, a.Count) })
	events = events[:min(len(events), 8)]
	low, high := 0.0, 0.0
	widest := events[0]
	for _, e := range events {
		low, high = min(low, e.Low), max(high, e.High)
		if e.High-e.Low > widest.High-widest.Low {
			widest = e
		}
	}
	step := max(1, chart.AxisStep(high-low))
	low, high = math.Floor(low/step)*step, math.Ceil(high/step)*step
	if low == high {
		low, high = -step, step
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		return localFinalSpread(l, events, widest, low, high, step)
	})
}

func localFinalSpread(l locale.Locale, events []chart.Spread, widest chart.Spread, low, high, step float64) *chart.Chart {
	c := chart.Spreads(l, "How much can a finalist's pace change?",
		l.Text("The dot is the median change in average time from first round to final; the line covers the middle half of matched results. Left of zero means faster. Only valid averages by the same person at the same competition count. Shows up to eight events with the most pairs, at least 100 each."),
		"orange", events, low, high, step, changeAxis(l), "%s pairs")
	c.ID, c.XName = "finals-pace", "Change in average time"
	c.Head = l.Labels("Event", "25th percentile", "Median time change", "75th percentile", "Paired results")
	c.Observation = l.Text("%s had the widest middle half among the events shown: %s to %s, around a median of %s (%s pairs). This describes results, not the effect of pressure.",
		l.Text(widest.Name), l.PercentText(changeText(widest.Low)), l.PercentText(changeText(widest.High)), l.PercentText(changeText(widest.Mid)), l.Count(widest.Count))
	return c
}

func changeAxis(l locale.Locale) chart.SpreadAxis {
	return chart.SpreadAxis{
		Axis: func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", v)) },
		Raw:  changeText,
		Text: func(v float64) string { return l.PercentText(changeText(v)) },
	}
}

func changeText(v float64) string {
	if math.Abs(v) < .05 {
		return "0.0%"
	}
	return fmt.Sprintf("%+.1f%%", v)
}
