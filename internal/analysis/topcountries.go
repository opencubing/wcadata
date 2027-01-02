package analysis

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	topPeople    = 100
	minNewcomers = 100
)

func topCountries(data *snapshot.Snapshot, event int) (*chart.Chart, error) {
	kind, err := UsualKind(data, event)
	if err != nil {
		return nil, err
	}
	ranking, err := data.Ranking(event, kind, 0)
	if err != nil {
		return nil, err
	}
	entries, total := data.Page(ranking, kind, snapshot.Region{}, 0, topPeople)
	if total < topPeople {
		return nil, nil
	}
	people := make([]int, len(data.Countries))
	for _, e := range entries {
		people[data.ResultCountry[e.Result]]++
	}
	countries := largest(people)
	legend, e := continentLegend(data, countries), data.Events[event]
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, i := range countries {
			country := data.Countries[i]
			b := countBar(l.Region(country.ISO2, country.Name), people[i], l.Text("people"))
			b.Text = l.Count(people[i])
			bars = append(bars, inCountry(data, i, b))
		}
		c := countChart("Who fills the world top 100?",
			l.Text("Country representation among the top %d competitors by %s %s, using one best result per person.",
				topPeople, EventInSentence(l, e), l.Text(KindName(kind))), "", bars)
		c.Head = l.Labels("Country", "People")
		c.Legend = legend
		for i, country := range countries {
			c.Rows[i][1] = locale.FormatCount(people[country])
		}
		return c
	}), nil
}

// Whole years would leave little to compare each January.
func growingCountries(data *snapshot.Snapshot) *chart.Chart {
	debut, _ := careers(data)
	year, before := yearsAgo(data, 1), yearsAgo(data, 2)
	recent, earlier := make([]int, len(data.Countries)), make([]int, len(data.Countries))
	for p, c := range debut {
		if int(c) == len(data.CompetitionDate) {
			continue
		}
		switch date := data.CompetitionDate[c]; {
		case date > year:
			recent[data.PersonCountry[p]]++
		case date > before:
			earlier[data.PersonCountry[p]]++
		}
	}
	growth := make([]float64, len(data.Countries))
	var countries []int
	for c, n := range earlier {
		if n >= minNewcomers && recent[c] > n {
			growth[c] = 100 * float64(recent[c]-n) / float64(n)
			countries = append(countries, c)
		}
	}
	if len(countries) == 0 {
		return nil
	}
	slices.SortStableFunc(countries, func(a, b int) int { return descending(growth[a], growth[b]) })
	countries = countries[:min(len(countries), MaxBars)]
	legend := continentLegend(data, countries)
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, c := range countries {
			country := data.Countries[c]
			b := growthBar(l.Region(country.ISO2, country.Name), growth[c], earlier[c], "started the year before", recent[c], "in the last 12 months")
			b.Text = l.PercentText(b.Text)
			b.Tip = []string{l.Text("%s in the last 12 months", l.Count(recent[c])), l.Text("%s started the year before", l.Count(earlier[c]))}
			bars = append(bars, inCountry(data, c, b))
		}
		c := percentChart("Where is cubing growing fastest?",
			l.Text("Increase in first-time competitors in the latest 12 months compared with the previous 12. Only countries that grew from at least %d newcomers are shown.", minNewcomers), "", bars)
		c.Head = l.Labels("Country", "Growth", "Year before", "Last 12 months")
		c.Legend = legend
		for i, b := range bars {
			c.Rows[i][1] = fmt.Sprintf("+%.0f%%", b.Value)
		}
		return c
	})
}

func inCountry(data *snapshot.Snapshot, country int, b chart.Bar) chart.Bar {
	c := data.Countries[country]
	b.Icon, b.Color = strings.ToLower(c.ISO2), slug(data.Continents[c.Continent].Name)
	return b
}

func continentLegend(data *snapshot.Snapshot, countries []int) []chart.Legend {
	used := make([]bool, len(data.Continents))
	for _, c := range countries {
		used[data.Countries[c].Continent] = true
	}
	var all []chart.Legend
	for i, continent := range data.Continents {
		if used[i] {
			all = append(all, chart.Legend{Color: slug(continent.Name), Name: continent.Name})
		}
	}
	return all
}
