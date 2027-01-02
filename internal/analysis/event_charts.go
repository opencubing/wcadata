package analysis

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// The last year before the pandemic stopped competitions.
const baseYear = 2019

type eventUse struct {
	base, recent   int // people in baseYear and in the last twelve months
	rounds, failed int // results with an attempt, and those without a valid one
}

func EventUses(data *snapshot.Snapshot) []eventUse {
	uses := make([]eventUse, len(data.Events))
	yearAgo := yearsAgo(data, 1)
	for i := range uses {
		u := &uses[i]
		base, recent := make([]bool, len(data.PersonID)), make([]bool, len(data.PersonID))
		from, to := data.EventResults(i)
		for r := from; r < to; r++ {
			switch single := data.ResultSingle[r]; {
			case single > 0:
				u.rounds++
			case single == -1: // DNF
				u.rounds++
				u.failed++
			}
			p, date := data.ResultPerson[r], data.CompetitionDate[data.ResultCompetition[r]]
			if date/10000 == baseYear && !base[p] {
				base[p] = true
				u.base++
			}
			if date > yearAgo && !recent[p] {
				recent[p] = true
				u.recent++
			}
		}
	}
	return uses
}

func growingEvents(data *snapshot.Snapshot, uses []eventUse) *chart.Chart {
	var eligible []int
	for i, u := range uses {
		if u.base > 0 && u.recent > u.base {
			eligible = append(eligible, i)
		}
	}
	if len(eligible) == 0 {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, i := range eligible {
			u, e := uses[i], data.Events[i]
			growth := 100 * float64(u.recent-u.base) / float64(u.base)
			bars = append(bars, chart.Bar{Name: l.Text(e.Name), Icon: e.ID, Value: growth, Text: l.PercentText(fmt.Sprintf("+%.0f%%", growth)),
				Tip: []string{l.Text("%s in the last 12 months", l.Count(u.recent)), l.Text("%s in %d", l.Count(u.base), baseYear)},
				Row: []string{locale.FormatCount(u.base), locale.FormatCount(u.recent)}})
		}
		sortBars(bars)
		c := percentChart("Which events are growing?",
			l.Text("Participation in the latest 12 months compared with %d, the pre-pandemic baseline. Only events with higher participation are shown.", baseYear), "orange", bars)
		c.Head = []string{l.Text("Event"), l.Text("Growth"), l.Text("People in %d", baseYear), l.Text("Last 12 months")}
		for i, b := range bars {
			c.Rows[i][1] = fmt.Sprintf("+%.0f%%", b.Value)
		}
		return c
	})
}

func failedRounds(data *snapshot.Snapshot, uses []eventUse) *chart.Chart {
	var eligible []int
	for i, u := range uses {
		if u.recent > 0 && u.rounds > 0 {
			eligible = append(eligible, i)
		}
	}
	if len(eligible) == 0 {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		raw := make(map[string]string, len(eligible))
		for _, i := range eligible {
			u, e := uses[i], data.Events[i]
			share := 100 * float64(u.failed) / float64(u.rounds)
			raw[e.ID] = locale.Percent(share, u.failed)
			bars = append(bars, chart.Bar{
				Name: l.Text(e.Name), Value: share, Text: l.PercentText(raw[e.ID]), Icon: e.ID,
				Tip: []string{l.Text("of results"), l.Text("%s failed", l.Count(u.failed)), l.Text("%s in total", l.Count(u.rounds))},
				Row: []string{locale.FormatCount(u.failed), locale.FormatCount(u.rounds)},
			})
		}
		sortBars(bars)
		c := percentChart("Which events have the most rounds without a valid result?",
			l.Text("Share of competitor-rounds with a DNF and no valid single. Rounds where the competitor did not start are excluded. This is not the failure rate of individual attempts."), "orange", bars)
		c.Head = l.Labels("Event", "Share", "Failed", "Total")
		for i, b := range bars {
			c.Rows[i][1] = raw[b.Icon]
		}
		return c
	})
}

func sortBars(bars []chart.Bar) {
	slices.SortStableFunc(bars, func(a, b chart.Bar) int { return descending(a.Value, b.Value) })
}

func compareEvents(data *snapshot.Snapshot) (faster, distance, gap *chart.Chart, err error) {
	var changes, ratios, gaps []chart.Bar
	last := data.ExportDate.UTC().Year() - 1
	bestSingle := make([]int32, len(data.PersonID))
	for i, e := range data.Events {
		if e.Format != "time" {
			continue
		}
		kind, err := UsualKind(data, i)
		if err != nil {
			return nil, nil, nil, err
		}
		all, err := data.Ranking(i, kind, 0)
		if err != nil {
			return nil, nil, nil, err
		}
		results := worldResults(data, all, kind)
		if len(results) >= 2 {
			mid, best := middleResult(results), float64(results[0])
			ratio := mid / best
			ratios = append(ratios, chart.Bar{Name: e.Name, Icon: e.ID, Value: ratio, Text: fmt.Sprintf("%.1f times", ratio),
				Tip: []string{chart.TimeText(mid/100) + " median", chart.TimeText(best/100) + " best", KindName(kind)},
				Row: []string{chart.TimeText(mid / 100), chart.TimeText(best / 100), KindName(kind)}})
		}
		var fastest [2]float64
		for j, year := range []int{last - 10, last} {
			if year < data.FirstYear || year > data.LastYear {
				continue
			}
			r, err := data.Ranking(i, kind, year)
			if err != nil {
				return nil, nil, nil, err
			}
			values := worldResults(data, r, kind)
			if len(values) >= 100 {
				fastest[j] = middleResult(values[:100])
			}
		}
		if before, after := fastest[0], fastest[1]; before > 0 && after > 0 {
			change := 100 * (before - after) / before
			changes = append(changes, chart.Bar{Name: e.Name, Icon: e.ID, Value: change, Text: fmt.Sprintf("%+.1f%%", change),
				Tip: []string{fmt.Sprintf("%d: %s", last-10, chart.TimeText(before/100)), fmt.Sprintf("%d: %s", last, chart.TimeText(after/100)), KindName(kind)},
				Row: []string{chart.TimeText(before / 100), chart.TimeText(after / 100), KindName(kind)}})
		}
		clear(bestSingle)
		from, to := data.EventResults(i)
		for r := from; r < to; r++ {
			p, single := data.ResultPerson[r], data.ResultSingle[r]
			if single > 0 && (bestSingle[p] == 0 || single < bestSingle[p]) {
				bestSingle[p] = single
			}
		}
		averages, err := data.Ranking(i, snapshot.Average, 0)
		if err != nil {
			return nil, nil, nil, err
		}
		var shares []float64
		for j, r := range averages.Result {
			if !averages.WorldBest(j) {
				continue
			}
			single, average := bestSingle[data.ResultPerson[r]], data.ResultAverage[r]
			if single > 0 && average > 0 {
				shares = append(shares, 100*float64(average-single)/float64(average))
			}
		}
		if len(shares) >= 2 {
			slices.Sort(shares)
			share := (shares[(len(shares)-1)/2] + shares[len(shares)/2]) / 2
			gaps = append(gaps, chart.Bar{Name: e.Name, Icon: e.ID, Value: share, Text: fmt.Sprintf("%.1f%%", share),
				Tip: []string{locale.FormatCount(len(shares)) + " people with both"}, Row: []string{locale.FormatCount(len(shares))}})
		}
	}
	if len(changes) != 0 {
		sortBars(changes)
		span := max(0, changes[0].Value) - min(0, changes[len(changes)-1].Value)
		faster = chart.Localized(func(l locale.Locale) *chart.Chart {
			return eventComparison(l, "Which events got faster?", l.Text("Percentage improvement in the median result of the top 100 competitors from %d to %d. The top 100 is selected separately each year. Negative values indicate slower times.", last-10, last),
				changes, max(1, chart.AxisStep(span)), l.Labels("Event", "Drop", strconv.Itoa(last-10), strconv.Itoa(last), "Result type"), func(b *chart.Bar) {
					b.Text = l.PercentText(b.Text)
					b.Tip = []string{fmt.Sprintf("%d: %s", last-10, l.Decimal(b.Row[0])), fmt.Sprintf("%d: %s", last, l.Decimal(b.Row[1])), l.Text(b.Row[2])}
					b.Row = []string{b.Row[0], b.Row[1], l.Text(b.Row[2])}
				})
		})
	}
	if len(ratios) != 0 {
		sortBars(ratios)
		distance = chart.Localized(func(l locale.Locale) *chart.Chart {
			c := eventComparison(l, "How far is everyone from the fastest?", l.Text("The median best time divided by the fastest time for each event. Both use the same result type. A value of 2 means the median is twice as long."),
				ratios, chart.AxisStep(ratios[0].Value), l.Labels("Event", "Ratio", "Median", "Fastest", "Result type"), func(b *chart.Bar) {
					b.Text = l.Text("%s times", l.Decimal(fmt.Sprintf("%.1f", b.Value)))
					b.Tip = []string{l.Text("%s median", l.Decimal(b.Row[0])), l.Text("%s best", l.Decimal(b.Row[1])), l.Text(b.Row[2])}
					b.Row = []string{b.Row[0], b.Row[1], l.Text(b.Row[2])}
				})
			for i, b := range ratios {
				c.Rows[i][1] = l.Text("%s times", fmt.Sprintf("%.1f", b.Value))
			}
			return c
		})
	}
	if len(gaps) != 0 {
		sortBars(gaps)
		gap = chart.Localized(func(l locale.Locale) *chart.Chart {
			return eventComparison(l, "How much faster is a best single?", l.Text("For each competitor, the gap between their best single and best average as a percentage of their average. Each bar shows the median gap among competitors with both results."),
				gaps, max(1, chart.AxisStep(max(0, gaps[0].Value))), l.Labels("Event", "Drop", "People"), func(b *chart.Bar) {
					b.Text = l.PercentText(b.Text)
					b.Tip = []string{l.Text("%s people with both", l.GroupedCount(b.Row[0]))}
				})
		})
	}
	return faster, distance, gap, nil
}

func eventComparison(l locale.Locale, title, note string, rows []chart.Bar, step float64, head []string, translate func(*chart.Bar)) *chart.Chart {
	bars := slices.Clone(rows)
	for i := range bars {
		bars[i].Name = l.Text(bars[i].Name)
		translate(&bars[i])
	}
	c := chart.Bars(title, note, bars, step)
	c.Color, c.Head = "orange", head
	for i, row := range rows {
		c.Rows[i][1] = row.Text
	}
	return c
}

func middleResult(values []int32) float64 {
	return (float64(values[(len(values)-1)/2]) + float64(values[len(values)/2])) / 2
}
