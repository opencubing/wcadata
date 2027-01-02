package analysis

import (
	"math/bits"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Calendar years since the debut: the last one of each group but the last.
var experienceLimits = []int{0, 2, 4, 9}

func fieldExperience(data *snapshot.Snapshot) *chart.Chart {
	first, years := chartYears(data)
	if len(years) == 0 {
		return nil
	}
	debut, _ := careers(data)
	groups := make([][]int, len(years))
	for i := range groups {
		groups[i] = make([]int, len(experienceLimits)+1)
	}
	for p, competed := range peopleByYear(data, 0, len(data.ResultPerson), first) {
		if competed == 0 {
			continue
		}
		start := int(data.CompetitionDate[debut[p]]/10000) - first
		for ; competed != 0; competed &= competed - 1 {
			year, i := bits.TrailingZeros64(competed), 0
			for i < len(experienceLimits) && year-start > experienceLimits[i] {
				i++
			}
			groups[year][i]++
		}
	}
	total := func(group []int) (n int) {
		for _, people := range group {
			n += people
		}
		return n
	}
	start := slices.IndexFunc(groups, func(g []int) bool { return total(g) >= minSample })
	if start < 0 || len(groups)-start < 2 {
		return nil
	}
	for i := range groups {
		if total(groups[i]) < minSample {
			groups[i] = nil
		}
	}
	last := len(groups) - 1
	if groups[last] != nil && unfinishedYear(data) != "" {
		last--
	}
	parts := []chart.Legend{{Color: "tenure-0", Name: "First year"}, {Color: "tenure-1", Name: "1 to 2 years"}, {Color: "tenure-2", Name: "3 to 4 years"}, {Color: "tenure-3", Name: "5 to 9 years"}, {Color: "tenure-4", Name: "10 years or more"}}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		c := stackYears(data, "How experienced are the people who compete?",
			l.Text("Share of the people who competed each year, by calendar years since their first competition. Each person counts once per year. Years with fewer than %d people are left out.", minSample),
			"blue", first+start, years[start:], groups[start:], parts, true, "Total people", l)
		if g := groups[last]; g != nil {
			n, veterans := total(g), g[3]+g[4]
			c.Observation = l.Text("In %d, %s were in their first year, and %s had started at least five years earlier.",
				first+last, l.Percentage(100*float64(g[0])/float64(n), g[0]), l.Percentage(100*float64(veterans)/float64(n), veterans))
		}
		return c
	})
}
