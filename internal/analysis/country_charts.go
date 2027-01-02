package analysis

import (
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func stayingCountries(data *snapshot.Snapshot) *chart.Chart {
	_, countries := retainedPeople(data)
	var bars []chart.Bar
	var indexes []int
	for i, r := range countries {
		if r.people[0] < minSample {
			continue
		}
		n := r.stayed[0]
		share := r.share(0)
		b := chart.Bar{Name: data.Countries[i].Name, Value: share, Text: locale.Percent(share, n),
			Row: []string{locale.FormatCount(n), locale.FormatCount(r.people[0])}}
		bars = append(bars, inCountry(data, i, b))
	}
	if len(bars) == 0 {
		return nil
	}
	sortBars(bars)
	bars = bars[:min(len(bars), MaxBars)]
	for i, c := range data.Countries {
		if slices.ContainsFunc(bars, func(b chart.Bar) bool { return b.Name == c.Name }) {
			indexes = append(indexes, i)
		}
	}
	legend := continentLegend(data, indexes)
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		local := slices.Clone(bars)
		for i := range local {
			b := &local[i]
			b.Name, b.Text = l.Region(b.Icon, b.Name), l.PercentText(b.Text)
			b.Tip = []string{l.Text("%s of %s people", l.GroupedCount(b.Row[0]), l.GroupedCount(b.Row[1]))}
		}
		c := percentChart("Where do people keep competing?",
			l.Text("Among everyone who made their debut at least one year ago, the share who competed again a year or more after it. Countries with fewer than %d of them are excluded.", minSample),
			"mixed", local)
		c.Head = l.Labels("Country", "Share", "Competed again", "Started")
		c.Legend = legend
		for i, row := range bars {
			c.Rows[i][1] = row.Text
		}
		return c
	})
}

func countryEventShares(data *snapshot.Snapshot, uses []eventUse, people []int, total int) ([]*chart.Chart, error) {
	return eventShares(data, uses, people, total, func(person int) int { return int(data.PersonCountry[person]) },
		"For each active event, the share of this country's competitors with a valid single. The worldwide share provides a reference for the same event.", "Country share",
		func(i int) (string, func(locale.Locale) string) {
			c := data.Countries[i]
			return slug(data.Continents[c.Continent].Name), func(l locale.Locale) string { return l.Region(c.ISO2, c.Name) }
		})
}

func eventShares(data *snapshot.Snapshot, uses []eventUse, people []int, total int, groupOf func(person int) int, note, heading string,
	identity func(group int) (color string, name func(locale.Locale) string)) ([]*chart.Chart, error) {
	groups := make([][]chart.DotRow, len(people))
	for i, e := range data.Events {
		if uses[i].recent == 0 {
			continue
		}
		ranking, err := data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return nil, err
		}
		counts, worldwide := make([]int, len(people)), 0
		for j, r := range ranking.Result {
			if ranking.WorldBest(j) {
				counts[groupOf(int(data.ResultPerson[r]))]++
				worldwide++
			}
		}
		if worldwide == 0 || total == 0 {
			continue
		}
		world := 100 * float64(worldwide) / float64(total)
		for c, n := range counts {
			if people[c] < minCountryPeople {
				continue
			}
			share := 100 * float64(n) / float64(people[c])
			groups[c] = append(groups[c], chart.DotRow{Name: e.Name, Icon: e.ID, From: world, To: share, Text: locale.Percent(share, n), Row: []string{locale.FormatCount(n), locale.Percent(world, worldwide)}})
		}
	}
	charts := make([]*chart.Chart, len(people))
	for i, events := range groups {
		if len(events) == 0 {
			continue
		}
		slices.SortStableFunc(events, func(a, b chart.DotRow) int { return descending(a.To, b.To) })
		if events[0].To == 0 {
			continue
		}
		events = events[:min(len(events), MaxBars)]
		highest := 0.0
		for _, e := range events {
			highest = max(highest, e.From, e.To)
		}
		step := chart.AxisStep(highest)
		color, name := identity(i)
		charts[i] = chart.Localized(func(l locale.Locale) *chart.Chart {
			rows := slices.Clone(events)
			for i := range rows {
				r := &rows[i]
				r.Name, r.Text = l.Text(r.Name), l.PercentText(r.Text)
				r.Tip = []string{l.Text("%s people", l.GroupedCount(r.Row[0])), l.Text("%s in the world", l.PercentText(r.Row[1]))}
			}
			c := chart.DotRows("What do people compete in?", l.Text(note), rows, 0, chart.AxisTop(highest, step), step,
				func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", v)) }, []chart.Legend{{Color: color, Name: name(l)}, {Color: "world", Name: l.Text("World")}})
			c.ID, c.Name, c.Head = "events", "Events people compete in", l.Labels("Event", heading, "People", "World share")
			for i, e := range events {
				c.Rows[i][1] = e.Text
			}
			return c
		})
	}
	return charts, nil
}

func competitionsByCountry(data *snapshot.Snapshot, first, years int, sizes []int) [][]int {
	counts := make([][]int, len(data.Countries))
	for i, c := range data.CompetitionCountry {
		y := int(data.CompetitionDate[i]/10000) - first
		if sizes[i] == 0 || y < 0 || y >= years {
			continue
		}
		if counts[c] == nil {
			counts[c] = make([]int, years)
		}
		counts[c][y]++
	}
	return counts
}

func hostedCompetitions(data *snapshot.Snapshot, first int, counts []int, color string) *chart.Chart {
	start := slices.IndexFunc(counts, func(n int) bool { return n > 0 })
	if start < 0 {
		return nil
	}
	c := annualCountChart(data, "How many competitions does it hold?", "Annual count of competitions with published results, assigned to the host country rather than the countries competitors represented.", color,
		yearNames(first+start, len(counts)-start), counts[start:], "Competitions", "competitions", true)
	c.ID, c.Name = "held", "Competitions held"
	return c
}
