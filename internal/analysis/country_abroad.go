package analysis

import (
	"cmp"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	minAbroadVisits     = 500
	minHomeCompetitions = 10
)

func competingAbroad(data *snapshot.Snapshot, sizes []int) *chart.Chart {
	if len(data.CompetitionCountry) != len(sizes) {
		return nil
	}
	since := yearsAgo(data, 2)
	eligible := make([]bool, len(sizes))
	hosted := make([]int, len(data.Countries))
	for c, n := range sizes {
		host := data.CompetitionCountry[c]
		if n > 0 && data.CompetitionDate[c] > since && isSingleCountry(data.Countries[host]) {
			eligible[c] = true
			hosted[host]++
		}
	}
	type visit struct{ person, competition uint32 }
	seen := map[visit]bool{}
	visits, abroad := make([]int, len(data.Countries)), make([]int, len(data.Countries))
	allVisits, allAbroad := 0, 0
	for r, c := range data.ResultCompetition {
		if !eligible[c] {
			continue
		}
		v := visit{data.ResultPerson[r], c}
		if seen[v] {
			continue
		}
		seen[v] = true
		country := data.ResultCountry[r]
		visits[country]++
		allVisits++
		if country != data.CompetitionCountry[c] {
			abroad[country]++
			allAbroad++
		}
	}
	share := func(country int) float64 { return 100 * float64(abroad[country]) / float64(visits[country]) }
	var travelers []int
	for country, n := range visits {
		if n >= minAbroadVisits && hosted[country] >= minHomeCompetitions && isSingleCountry(data.Countries[country]) {
			travelers = append(travelers, country)
		}
	}
	if len(travelers) < 2 {
		return nil
	}
	slices.SortStableFunc(travelers, func(a, b int) int { return cmp.Compare(share(b), share(a)) })
	travelers = travelers[:min(len(travelers), MaxBars)]
	legend := continentLegend(data, travelers)
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, i := range travelers {
			country := data.Countries[i]
			bars = append(bars, inCountry(data, i, chart.Bar{
				Name: l.Region(country.ISO2, country.Name), Value: share(i), Text: l.Percentage(share(i), abroad[i]),
				Tip: []string{l.Text("visits abroad"), l.Text("%s of %s", l.Count(abroad[i]), l.Count(visits[i]))},
				Row: []string{locale.FormatCount(abroad[i]), locale.FormatCount(visits[i]), locale.FormatCount(hosted[i])},
			}))
		}
		c := percentChart("Whose competitors travel abroad the most?",
			l.Text("Share of competition visits made outside the country a competitor represented, over the last 24 months. Each person counts once per competition, and multi-country competitions are excluded. Only countries that hosted at least %d competitions and whose competitors made at least %d visits are shown, up to %d.", minHomeCompetitions, minAbroadVisits, MaxBars),
			"", bars)
		c.Head = l.Labels("Country", "Share abroad", "Visits abroad", "Competitor visits", "Competitions at home")
		c.Legend = legend
		for i, country := range travelers {
			c.Rows[i][1] = locale.Percent(share(country), abroad[country])
		}
		c.Observation = l.Text("%s: %s of its competitors' visits were outside the country, compared with %s across all countries.",
			bars[0].Name, bars[0].Text, l.Percentage(100*float64(allAbroad)/float64(allVisits), allAbroad))
		return c
	})
}
