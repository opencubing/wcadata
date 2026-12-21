package web

import (
	"slices"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func stayingCountries(data *snapshot.Snapshot) *chart {
	_, countries := retainedPeople(data)
	var bars []bar
	var indexes []int
	for i, r := range countries {
		if r.people < minSample {
			continue
		}
		n := r.stayed[0]
		share := r.share(0)
		b := bar{Name: data.Countries[i].Name, Value: share, Text: percent(share, n),
			Row: []string{formatCount(n), formatCount(r.people)}}
		bars = append(bars, inCountry(data, i, b))
	}
	if len(bars) == 0 {
		return nil
	}
	sortBars(bars)
	bars = bars[:min(len(bars), maxBars)]
	for i, c := range data.Countries {
		if slices.ContainsFunc(bars, func(b bar) bool { return b.Name == c.Name }) {
			indexes = append(indexes, i)
		}
	}
	legend, last := continentLegend(data, indexes), lastRetentionStart(data)
	return localizedChart(func(l locale) *chart {
		local := slices.Clone(bars)
		for i := range local {
			b := &local[i]
			b.Name, b.Text = l.region(b.Icon, b.Name), l.percentText(b.Text)
			b.Tip = []string{l.text("%s of %s people", l.groupedCount(b.Row[0]), l.groupedCount(b.Row[1]))}
		}
		c := percentChart("Where do people keep competing?",
			l.text("Among competitors who made their debut from %d to %d, the share who returned at least one year later. Countries with fewer than %d newcomers are excluded.", firstRetentionStart, last, minSample),
			"mixed", local)
		c.Head = l.labels("Country", "Share", "Competed again", "Started")
		c.Legend = legend
		for i, row := range bars {
			c.Rows[i][1] = row.Text
		}
		return c
	})
}

func countryEventShares(data *snapshot.Snapshot, uses []eventUse, people []int, total int) ([]*chart, error) {
	bars := make([][]bar, len(data.Countries))
	for i, e := range data.Events {
		if uses[i].recent == 0 {
			continue
		}
		ranking, err := data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return nil, err
		}
		counts, worldwide := make([]int, len(data.Countries)), 0
		for j, r := range ranking.Result {
			if ranking.WorldBest(j) {
				counts[data.PersonCountry[data.ResultPerson[r]]]++
				worldwide++
			}
		}
		if worldwide == 0 || total == 0 {
			continue
		}
		world := percent(100*float64(worldwide)/float64(total), worldwide)
		for c, n := range counts {
			if people[c] < minCountryPeople {
				continue
			}
			share := 100 * float64(n) / float64(people[c])
			bars[c] = append(bars[c], bar{Name: e.Name, Icon: e.ID, Value: share, Text: percent(share, n), Row: []string{formatCount(n), world}})
		}
	}
	charts := make([]*chart, len(data.Countries))
	for i, b := range bars {
		if len(b) == 0 {
			continue
		}
		sortBars(b)
		if b[0].Value == 0 {
			continue
		}
		b = b[:min(len(b), maxBars)]
		charts[i] = localizedChart(func(l locale) *chart {
			bars := slices.Clone(b)
			for i := range bars {
				row := &bars[i]
				row.Name, row.Text = l.text(row.Name), l.percentText(row.Text)
				row.Tip = []string{l.text("%s people here", l.groupedCount(row.Row[0])), l.text("%s in the world", l.percentText(row.Row[1]))}
			}
			c := percentChart("What do people compete in?", l.text("For each active event, the share of this country's competitors with a valid single. The worldwide share provides a reference for the same event."), "", bars)
			c.ID, c.Name, c.Head = "events", "Events people compete in", l.labels("Event", "Country share", "People", "World share")
			for i, row := range b {
				c.Rows[i][1] = row.Text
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

func hostedCompetitions(data *snapshot.Snapshot, first int, counts []int, color string) *chart {
	start := slices.IndexFunc(counts, func(n int) bool { return n > 0 })
	if start < 0 {
		return nil
	}
	c := annualCountChart(data, "How many competitions does it hold?", "Annual count of competitions with published results, assigned to the host country rather than the countries competitors represented.", color,
		yearNames(first+start, len(counts)-start), counts[start:], "Competitions", "competitions", true)
	c.ID, c.Name = "held", "Competitions held"
	return c
}
