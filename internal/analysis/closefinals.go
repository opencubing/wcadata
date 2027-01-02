package analysis

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func closestFinals(data *snapshot.Snapshot) (*chart.Chart, error) {
	type closeness struct {
		event, finals int
		gap           float64
	}
	var events []closeness
	yearAgo := yearsAgo(data, 1)
	for i, e := range data.Events {
		kind, err := UsualKind(data, i)
		if err != nil {
			return nil, err
		}
		if e.Format != "time" || kind != snapshot.Average {
			continue
		}
		var gaps []float64
		for _, p := range podiums(data, i) {
			if data.CompetitionDate[p.competition] > yearAgo {
				gaps = append(gaps, 100*float64(p.second-p.winner)/float64(p.winner))
			}
		}
		if len(gaps) >= minFinals {
			events = append(events, closeness{i, len(gaps), medianChange(gaps)})
		}
	}
	if len(events) < 2 {
		return nil, nil
	}
	slices.SortStableFunc(events, func(a, b closeness) int { return cmp.Compare(a.gap, b.gap) })
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, c := range events {
			e := data.Events[c.event]
			bars = append(bars, chart.Bar{Name: l.Text(e.Name), Icon: e.ID, Value: c.gap, Text: l.PercentText(fmt.Sprintf("%.1f%%", c.gap)),
				Tip: []string{l.Text("median gap"), l.Text("%s finals", l.Count(c.finals))}, Row: []string{locale.FormatCount(c.finals)}})
		}
		c := percentChart("Which events have the closest finals?",
			l.Text("Median gap between first and second place in the finals of the last 12 months, as a percentage of the winner's average. Only timed events compared by average are included. Only finals with at least three valid averages count, and each event needs at least %d of them. Closest first.", minFinals),
			"orange", bars)
		c.Head = l.Labels("Event", "Median gap", "Finals")
		for i, e := range events {
			c.Rows[i][1] = fmt.Sprintf("%.1f%%", e.gap)
		}
		first, last := bars[0], bars[len(bars)-1]
		c.Observation = l.Text("%s has the closest finals: second place is typically %s slower than the winner. The widest gap is in %s, at %s.", first.Name, first.Text, last.Name, last.Text)
		return c
	}), nil
}
