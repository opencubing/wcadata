package web

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	topPeople    = 100
	minNewcomers = 100
)

func topCountries(data *snapshot.Snapshot, event int) (*chart, error) {
	kind, err := usualKind(data, event)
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
	var bars []bar
	var countries []int
	for _, c := range largest(people) {
		countries = append(countries, c)
		bars = append(bars, inCountry(data, c, countBar(data.Countries[c].Name, people[c], "people")))
	}
	c := countChart("Who fills the world top 100?",
		fmt.Sprintf("Country representation among the top %d competitors by %s %s, using one best result per person.", topPeople, data.Events[event].Name, kindName(kind)), "", bars)
	c.Head = []string{"Country", "People"}
	c.Legend = continentLegend(data, countries)
	return c, nil
}

// Whole years would leave little to compare each January.
func growingCountries(data *snapshot.Snapshot) *chart {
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
	countries = countries[:min(len(countries), maxBars)]
	var bars []bar
	for _, c := range countries {
		bars = append(bars, inCountry(data, c, growthBar(data.Countries[c].Name, growth[c], earlier[c], "started the year before", recent[c], "in the last 12 months")))
	}
	c := percentChart("Where is cubing growing fastest?",
		fmt.Sprintf("Increase in first-time competitors in the latest 12 months compared with the previous 12. Only countries that grew from at least %d newcomers are shown.", minNewcomers), "", bars)
	c.Head = []string{"Country", "Growth", "Year before", "Last 12 months"}
	c.Legend = continentLegend(data, countries)
	return c
}

func inCountry(data *snapshot.Snapshot, country int, b bar) bar {
	c := data.Countries[country]
	b.Icon, b.Color = strings.ToLower(c.ISO2), slug(data.Continents[c.Continent].Name)
	return b
}

func continentLegend(data *snapshot.Snapshot, countries []int) []legend {
	used := make([]bool, len(data.Continents))
	for _, c := range countries {
		used[data.Countries[c].Continent] = true
	}
	var all []legend
	for i, continent := range data.Continents {
		if used[i] {
			all = append(all, legend{slug(continent.Name), continent.Name})
		}
	}
	return all
}
