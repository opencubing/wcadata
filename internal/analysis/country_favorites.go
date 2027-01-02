package analysis

import (
	"cmp"
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	minActiveCompetitors  = 500
	maxFavoriteLabelRunes = 7
)

func countryFavorites(data *snapshot.Snapshot) *chart.Chart {
	since := yearsAgo(data, 2)
	type entrant struct {
		person  uint32
		country uint16
	}
	active := map[entrant]bool{}
	people := make([]int, len(data.Countries))
	entries, world := make([][]int, len(data.Events)), make([]int, len(data.Events))
	lastEntry := make([]int, len(data.PersonID))
	for e := range data.Events {
		entries[e] = make([]int, len(data.Countries))
		from, to := data.EventResults(e)
		for r := from; r < to; r++ {
			if data.CompetitionDate[data.ResultCompetition[r]] <= since {
				continue
			}
			who := entrant{data.ResultPerson[r], data.ResultCountry[r]}
			// Results of an event are in date order, so those of a person for one country are together.
			entry := e*len(data.Countries) + int(who.country) + 1
			if lastEntry[who.person] == entry {
				continue
			}
			lastEntry[who.person] = entry
			entries[e][who.country]++
			world[e]++
			if !active[who] {
				active[who] = true
				people[who.country]++
			}
		}
	}
	type favorite struct {
		country, event           int
		share, world, difference float64
	}
	var favorites []favorite
	for country, n := range people {
		if n < minActiveCompetitors {
			continue
		}
		best := favorite{country: country}
		for e := range data.Events {
			share, everywhere := 100*float64(entries[e][country])/float64(n), 100*float64(world[e])/float64(len(active))
			if share-everywhere > best.difference {
				best = favorite{country, e, share, everywhere, share - everywhere}
			}
		}
		if best.difference > 0 {
			favorites = append(favorites, best)
		}
	}
	if len(favorites) < 2 {
		return nil
	}
	slices.SortStableFunc(favorites, func(a, b favorite) int { return cmp.Compare(b.difference, a.difference) })
	favorites = favorites[:min(len(favorites), MaxBars)]
	shown := make([]int, len(favorites))
	for i, f := range favorites {
		shown[i] = f.country
	}
	legend := continentLegend(data, shown)
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, f := range favorites {
			country, event := data.Countries[f.country], data.Events[f.event]
			label := l.Text(factEvent(event))
			if utf8.RuneCountInString(label) > maxFavoriteLabelRunes {
				label = factEvent(event)
			}
			share, everywhere := locale.Percent(f.share, entries[f.event][f.country]), locale.Percent(f.world, world[f.event])
			difference := fmt.Sprintf("+%.1f", f.difference)
			bars = append(bars, inCountry(data, f.country, chart.Bar{
				Name: l.Region(country.ISO2, country.Name), Value: f.difference, Text: label,
				Tip: []string{l.Text("%s of its competitors", l.PercentText(share)), l.Text("%s in the world", l.PercentText(everywhere)), l.Text("%s pp", l.Decimal(difference))},
				Row: []string{difference, share, everywhere, locale.FormatCount(people[f.country])},
			}))
		}
		c := percentChart("Which event stands out in each country?",
			l.Text("The event whose share of competitors is furthest above the worldwide share, in percentage points, among people who competed in the last 24 months. Entering an event counts, even without a valid result. Countries need at least %d competitors; the %d with the largest differences are shown.", minActiveCompetitors, MaxBars),
			"", bars)
		c.Head = l.Labels("Country", "Event", "Difference in percentage points", "Country share", "World share", "Competitors")
		c.Legend = legend
		for i, f := range favorites {
			c.Rows[i][1] = l.Text(data.Events[f.event].Name)
		}
		top := favorites[0]
		c.Observation = l.Text("%s: %s of its competitors entered %s, compared with %s worldwide.",
			bars[0].Name, l.Percentage(top.share, entries[top.event][top.country]), EventInSentence(l, data.Events[top.event]), l.Percentage(top.world, world[top.event]))
		return c
	})
}
