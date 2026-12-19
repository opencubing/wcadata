package web

import (
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	topPeople = 100 // who count as the best of the world
	// minNewcomers is how many people must have started in a country for its
	// growth to mean something.
	minNewcomers = 100
)

// topCountries counts the people of each country among the best of an event.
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
		bars = append(bars, countBar(data.Countries[c].Name, people[c], "people"))
	}
	c := countChart("Who fills the world top 100?",
		fmt.Sprintf("People of each country among the %d best %s %ss.", topPeople, data.Events[event].Name, kindName(kind)), "", bars)
	c.Head = []string{"Country", "People"}
	c.colorByContinent(data, countries)
	return c, nil
}

// growingCountries compares the people who started in the last twelve months
// with those of the twelve before. Whole years would leave little to compare
// each January.
func growingCountries(data *snapshot.Snapshot) *chart {
	debut, _ := careers(data)
	year, before := yearsAgo(data, 1), yearsAgo(data, 2)
	recent, earlier := make([]int, len(data.Countries)), make([]int, len(data.Countries))
	for p, c := range debut {
		if int(c) == len(data.CompetitionDate) {
			continue // a person without results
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
		bars = append(bars, growthBar(data.Countries[c].Name, growth[c], earlier[c], "started the year before", recent[c], "in the last 12 months"))
	}
	c := percentChart("Where is cubing growing fastest?",
		fmt.Sprintf("How many more people started in the last 12 months than in the 12 before. Only countries that grew, from at least %d people.", minNewcomers), "", bars)
	c.Head = []string{"Country", "Growth", "Year before", "Last 12 months"}
	c.colorByContinent(data, countries)
	return c
}

// colorByContinent gives each bar the color of the continent of its country.
func (c *chart) colorByContinent(data *snapshot.Snapshot, countries []int) {
	used := make([]bool, len(data.Continents))
	for i, country := range countries {
		continent := data.Countries[country].Continent
		c.Columns[i].Color = slug(data.Continents[continent].Name)
		used[continent] = true
	}
	for i, continent := range data.Continents {
		if used[i] {
			c.Legend = append(c.Legend, legend{slug(continent.Name), continent.Name})
		}
	}
}
