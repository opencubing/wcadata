package analysis

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func factBars(id, title, note, color string, head []string, bars []chart.Bar) *chart.Chart {
	if len(bars) == 0 {
		return nil
	}
	low, high := 0.0, 0.0
	for _, b := range bars {
		low, high = min(low, b.Value), max(high, b.Value)
	}
	c := chart.Bars(title, note, bars, chart.AxisStep(high-low))
	c.ID, c.Color, c.Head = id, color, head
	if !slices.ContainsFunc(bars, func(b chart.Bar) bool { return len([]rune(b.Name)) > 14 }) {
		chart.HorizontalColumns(c)
	} else {
		for i := range c.Bands {
			c.Bands[i].Focus = bars[i].Icon == ""
		}
	}
	return c
}

func localizedFacts(id, title, note, color string, head []string, rows []chart.Bar, display func(locale.Locale, *chart.Bar), observe func(locale.Locale, []chart.Bar) string) *chart.Chart {
	if len(rows) == 0 {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		bars := slices.Clone(rows)
		for i := range bars {
			b := &bars[i]
			b.Name = l.Text(b.Name)
			b.Text = factValue(l, b.Text)
			if display != nil {
				display(l, b)
			}
		}
		c := factBars(id, title, l.Text(note), color, l.Labels(head...), bars)
		for i, b := range rows {
			c.Rows[i][1] = b.Text
		}
		c.Observation = observe(l, bars)
		return c
	})
}

func factValue(l locale.Locale, value string) string {
	switch {
	case strings.HasSuffix(value, "%"):
		return l.PercentText(value)
	case strings.HasSuffix(value, " times"):
		return l.Text("%s times", l.Decimal(strings.TrimSuffix(value, " times")))
	case strings.HasSuffix(value, " pp"):
		return l.Text("%s pp", l.Decimal(strings.TrimSuffix(value, " pp")))
	case strings.Contains(value, "."):
		return l.Decimal(value)
	default:
		return l.GroupedCount(value)
	}
}

func displayShare(l locale.Locale, b *chart.Bar) {
	b.Tip = []string{l.Text("%s of %s", l.GroupedCount(b.Row[0]), l.GroupedCount(b.Row[1]))}
}

func leadingFacts(bars []chart.Bar) []chart.Bar {
	sortBars(bars)
	return bars[:min(len(bars), 10)]
}

func shareBar(name string, n, total int) chart.Bar {
	share := 100 * float64(n) / float64(total)
	count, size := locale.FormatCount(n), locale.FormatCount(total)
	return chart.Bar{Name: name, Value: share, Text: locale.Percent(share, n), Row: []string{count, size}, Tip: []string{count + " of " + size}}
}

func signedBar(name string, value float64, unit string, row ...string) chart.Bar {
	if math.Abs(value) < .05 {
		value = 0
	}
	return chart.Bar{Name: name, Value: value, Text: fmt.Sprintf("%+.1f%s", value, unit), Row: row}
}

func medianChange(values []float64) float64 {
	slices.Sort(values)
	return (values[(len(values)-1)/2] + values[len(values)/2]) / 2
}

func factEvent(e snapshot.Event) string {
	if name := ShortNames[e.ID]; name != "" {
		return name
	}
	return ShortEvent(e)
}

func factDate(date uint32) time.Time {
	return time.Date(int(date/10000), time.Month(date/100%100), int(date%100), 0, 0, 0, 0, time.UTC)
}

func landingSpeed(data *snapshot.Snapshot, year int) ([]*chart.Chart, error) {
	var thresholds *chart.Chart
	var gaps, consistency []chart.Bar
	bestSingle := make([]int32, len(data.PersonID))
	for e, event := range data.Events {
		if event.Format != "time" {
			continue
		}
		kind, err := UsualKind(data, e)
		if err != nil {
			return nil, err
		}
		values, err := yearResults(data, e, kind, year)
		if err != nil {
			return nil, err
		}
		if len(values) >= minSample {
			if event.ID == "333" {
				sample := samplesFromResults(values)
				thresholds = chart.Localized(func(l locale.Locale) *chart.Chart {
					c := distributionChart(l, event, kind, sample)
					if kind == snapshot.Average {
						c.Observation = subTenObservation(l, sample.subTen, sample.total)
					}
					return c
				})
				thresholds.ID = "speed-thresholds"
				thresholds.Title = "How rare is a sub-10 average?"
				thresholds.More = &chart.Link{Path: "/events/333#barriers", Text: "Explore 3x3x3 time barriers"}
				if year != 0 {
					thresholds.More.Path = fmt.Sprintf("/events/333#barriers-%d", year)
				}
				if kind != snapshot.Average {
					thresholds.Title = "How rare are fast 3x3x3 results?"
				}
			}
			elite := values[(len(values)-1)/100]
			median := middleResult(values)
			ratio := median / float64(elite)
			gaps = append(gaps, chart.Bar{Name: factEvent(event), Icon: event.ID, Value: ratio, Text: fmt.Sprintf("%.1f times", ratio),
				Row: []string{KindName(kind), fmt.Sprintf("%.2f", median/100), fmt.Sprintf("%.2f", float64(elite)/100), locale.FormatCount(len(values))}})
		}
		clear(bestSingle)
		from, to := yearResultRange(data, e, year)
		for r := from; r < to; r++ {
			p, v := data.ResultPerson[r], data.ResultSingle[r]
			if v > 0 && (bestSingle[p] == 0 || v < bestSingle[p]) {
				bestSingle[p] = v
			}
		}
		rank, err := data.Ranking(e, snapshot.Average, year)
		if err != nil {
			return nil, err
		}
		var shares []float64
		for i, r := range rank.Result {
			if single := bestSingle[data.ResultPerson[r]]; single > 0 && rank.WorldBest(i) {
				avg := data.ResultAverage[r]
				shares = append(shares, 100*float64(avg-single)/float64(avg))
			}
		}
		if len(shares) >= minSample {
			b := signedBar(factEvent(event), medianChange(shares), "%", locale.FormatCount(len(shares)))
			b.Icon = event.ID
			consistency = append(consistency, b)
		}
	}
	elite := localizedFacts("speed-elite-gap", "Where is the gap to the fastest 1% widest?",
		"Median personal best divided by the time needed to reach the fastest 1%. Each event uses either averages or singles throughout. Includes timed events with at least 100 competitors.", "blue",
		[]string{"Event", "Ratio", "Result type", "Median seconds", "Fastest 1% cutoff seconds", "Competitors"}, leadingFacts(gaps),
		func(l locale.Locale, b *chart.Bar) {
			b.Row = slices.Clone(b.Row)
			b.Row[0] = l.Text(b.Row[0])
		}, func(l locale.Locale, bars []chart.Bar) string {
			return l.Text("In %s, the median best took %s as long as the fastest 1%% cutoff.", bars[0].Name, bars[0].Text)
		})
	singles := localizedFacts("speed-single-gap", "Where does one great solve tell the least?",
		"For each competitor, compare their best single with their best average in the same event. Bars show the median percentage by which the single is faster. Includes timed events with at least 100 paired results.", "orange",
		[]string{"Event", "Median single advantage", "Competitors with both results"}, leadingFacts(consistency), nil,
		func(l locale.Locale, bars []chart.Bar) string {
			return l.Text("%s has the largest gap shown: a typical competitor's best single was %s faster than their best average.", bars[0].Name, strings.TrimPrefix(bars[0].Text, "+"))
		})
	return Present(thresholds, elite, singles), nil
}
