package analysis

import (
	"cmp"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	minFinals  = 20
	podiumSize = 3
)

// In the units of the export.
type podium struct {
	competition           uint32
	winner, second, third int32
}

func podiums(data *snapshot.Snapshot, event int) []podium {
	var all []podium
	from, to := data.EventResults(event)
	var averages []int32
	for start := from; start < to; {
		competition, end := data.ResultCompetition[start], start
		averages = averages[:0]
		for ; end < to && data.ResultCompetition[end] == competition; end++ {
			if data.ResultFlags[end]&snapshot.FinalRound != 0 && data.ResultAverage[end] > 0 {
				averages = append(averages, data.ResultAverage[end])
			}
		}
		if len(averages) >= podiumSize {
			slices.Sort(averages)
			all = append(all, podium{competition, averages[0], averages[1], averages[podiumSize-1]})
		}
		start = end
	}
	return all
}

func medianPodium(finals []podium) (winner, third float64) {
	middle := func(place func(podium) int32) float64 {
		values := make([]int32, len(finals))
		for i, f := range finals {
			values[i] = place(f)
		}
		slices.Sort(values)
		return middleResult(values)
	}
	return middle(func(p podium) int32 { return p.winner }), middle(func(p podium) int32 { return p.third })
}

// Only averages decide these events.
func winningAverage(data *snapshot.Snapshot, event int) (*chart.Chart, error) {
	e := data.Events[event]
	kind, err := UsualKind(data, event)
	if err != nil || e.Format != "time" || kind != snapshot.Average {
		return nil, err
	}
	first, years := chartYears(data)
	byYear := make([][]podium, len(years))
	for _, p := range podiums(data, event) {
		if y := int(data.CompetitionDate[p.competition]/10000) - first; y >= 0 {
			byYear[y] = append(byYear[y], p)
		}
	}
	enough := func(finals []podium) bool { return len(finals) >= minFinals }
	start := slices.IndexFunc(byYear, enough)
	if start < 0 {
		return nil, nil
	}
	first, years, byYear = first+start, years[start:], byYear[start:]
	winner, third := chart.NewSeries("Winner", len(years)), chart.NewSeries("Third place", len(years))
	slowest, shown, last := 0.0, 0, 0
	for i, finals := range byYear {
		if !enough(finals) {
			continue
		}
		w, t := medianPodium(finals)
		winner.Values[i], third.Values[i] = w/100, t/100
		slowest, shown, last = max(slowest, t), shown+1, i
	}
	if shown < 2 {
		return nil, nil
	}
	all, unit := []chart.Series{winner, third}, scaleOf(e, kind, slowest)
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		s := unit
		s.Text = func(v float64) string { return l.Decimal(unit.Text(v)) }
		c := chart.SizedLines("What average does it take to win?",
			l.Text("Median average of the winner and of third place in %s finals, in %s. Only finals with at least three valid averages count, and only years with at least %d of them.",
				EventInSentence(l, e), l.Text(unit.Name), minFinals)+localUnfinishedYear(l, data),
			"blue", years, chart.LocalSeries(l, all), s, chart.WideWidth, chart.WideHeight, false)
		c.Wide = true
		c.LocalizeWideYears(first, l)
		c.SetSeriesRows(all, unit.Text)
		c.Head = append(c.Head, l.Text("Finals"))
		for i, finals := range byYear {
			c.Rows[i] = append(c.Rows[i], locale.FormatCount(len(finals)))
		}
		c.Observation = l.Text("In %d, the median winner averaged %s and third place %s, across %s finals.",
			first+last, s.Text(winner.Values[last]), s.Text(third.Values[last]), l.Count(len(byYear[last])))
		return c
	}), nil
}

func hardestCountries(data *snapshot.Snapshot, event int) *chart.Chart {
	yearAgo := yearsAgo(data, 1)
	byCountry := make([][]podium, len(data.Countries))
	for _, p := range podiums(data, event) {
		if host := data.CompetitionCountry[p.competition]; data.CompetitionDate[p.competition] > yearAgo {
			byCountry[host] = append(byCountry[host], p)
		}
	}
	type host struct {
		country, finals int
		winner, third   float64
	}
	var hosts []host
	for country, finals := range byCountry {
		if len(finals) >= minFinals && isSingleCountry(data.Countries[country]) {
			w, t := medianPodium(finals)
			hosts = append(hosts, host{country, len(finals), w / 100, t / 100})
		}
	}
	if len(hosts) < 2 {
		return nil
	}
	slices.SortStableFunc(hosts, func(a, b host) int { return cmp.Compare(a.winner, b.winner) })
	hosts = hosts[:min(len(hosts), MaxBars)]
	slowest := 0.0
	indexes := make([]int, len(hosts))
	for i, h := range hosts {
		indexes[i], slowest = h.country, max(slowest, h.winner)
	}
	legend := continentLegend(data, indexes)
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, h := range hosts {
			country := data.Countries[h.country]
			bars = append(bars, inCountry(data, h.country, chart.Bar{
				Name: l.Region(country.ISO2, country.Name), Value: h.winner, Text: l.Decimal(chart.TimeText(h.winner)),
				Tip: []string{l.Text("median winning average"), l.Text("%s for third place", l.Decimal(chart.TimeText(h.third))), l.Text("%s finals", l.Count(h.finals))},
				Row: []string{chart.TimeText(h.third), locale.FormatCount(h.finals)},
			}))
		}
		c := chart.Bars("Where is it hardest to win at 3x3?",
			l.Text("Median winning average in the 3x3 finals held in each country over the last 12 months, in seconds. Only finals with at least three valid averages count, and only countries with at least %d of them. Shows up to %d countries, fastest first.", minFinals, MaxBars),
			bars, chart.AxisStep(slowest))
		c.Head = l.Labels("Country", "Winner", "Third place", "Finals")
		c.Legend = legend
		for i, h := range hosts {
			c.Rows[i][1] = chart.TimeText(h.winner)
		}
		fastest, last := bars[0], bars[len(bars)-1]
		c.Observation = l.Text("%s has the fastest median winner, at %s. The slowest of the countries shown is %s, at %s.", fastest.Name, fastest.Text, last.Name, last.Text)
		return c
	})
}
