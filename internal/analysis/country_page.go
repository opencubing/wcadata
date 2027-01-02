package analysis

import (
	"cmp"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	minCountryPeople = 10
	minEventPeople   = 20
	similarCountries = 6
)

type CountryPage struct {
	Section
	continent int
}

// People count for their current country.
func BuildCountryPages(data *snapshot.Snapshot, uses []eventUse, competitions, sizes []int) ([]*CountryPage, error) {
	first, years := chartYears(data)
	if len(years) == 0 {
		return nil, nil
	}
	people := make([]int, len(data.Countries))
	byYear := make([][]int, len(data.Countries))
	for c := range byYear {
		byYear[c] = make([]int, len(years))
	}
	total := 0
	for p, competed := range peopleByYear(data, 0, len(data.ResultPerson), first) {
		if competitions[p] > 0 {
			c := data.PersonCountry[p]
			people[c]++
			total++
			addYears(byYear[c], competed)
		}
	}
	order := make([]int, len(data.Countries))
	for c := range order {
		order[c] = c
	}
	slices.SortStableFunc(order, func(a, b int) int { return descending(people[a], people[b]) })
	best, err := bestEvents(data, uses)
	if err != nil {
		return nil, err
	}
	events, err := countryEventShares(data, uses, people, total)
	if err != nil {
		return nil, err
	}
	regulars := regularsByCountry(data, competitions)
	speeds, levels, err := cubeCards(data, first, len(years))
	if err != nil {
		return nil, err
	}
	starts := startsByCountry(data, first, len(years))
	world, stayed := retainedPeople(data)
	hosted := competitionsByCountry(data, first, len(years), sizes)

	var pages []*CountryPage
	used := map[string]bool{"fastest": true, "continents": true} // addresses that are taken
	for _, c := range data.Continents {
		used[slug(c.Name)] = true
	}
	for place, c := range order {
		if people[c] < minCountryPeople {
			break
		}
		country := data.Countries[c]
		id := countryID(country.Name)
		if id == "" || used[id] {
			id = strings.ToLower(country.ISO2)
		}
		used[id] = true
		color := slug(data.Continents[country.Continent].Name)
		var growth, newcomers, staying *chart.Chart
		if from := slices.IndexFunc(byYear[c], func(n int) bool { return n > 0 }); from >= 0 {
			growth = growthColumns(data, "Annual participation across all events. Each competitor counts once per year.", first+from, byYear[c][from:])
			newcomers = newcomerBars(data, "Competitors from this country, grouped by the year of their first recorded WCA competition.", color, first+from, starts[c][from:])
			newcomers.ID, newcomers.Name = "newcomers", "New competitors"
		}
		if stayed[c].people[0] >= minSample {
			staying = retentionBars(stayed[c], color, &world)
			staying.ID, staying.Name = "retention", "Returning competitors"
		}
		regular := countryRegulars(regulars[c], color)
		regular.ID, regular.Name = "regulars", "Competition regulars"
		regular.Head = []string{"Person", "Competitions"}
		if best[c] != nil {
			best[c].Color = color
			best[c].ID, best[c].Name = "strongest-events", "Strongest events"
		}
		if events[c] != nil {
			events[c].Color = color
		}
		n := people[c]
		share := 100 * float64(n) / float64(total)
		intro := func(l locale.Locale) (string, string) {
			return l.Region(country.ISO2, country.Name), l.Text("%s people have competed, %s of the world. It is number %d of all countries by people.",
				l.Count(n), l.Percentage(share, n), place+1)
		}
		heading, description := intro(locale.Locale{Tag: "en"})
		pages = append(pages, &CountryPage{continent: country.Continent, Section: Section{
			Path: "/countries/" + id, Name: "Countries", Heading: heading, Icon: strings.ToLower(country.ISO2),
			Intro: description, Introduction: intro,
			Cards:  Present(speeds[c], levels[c], growth),
			Charts: Present(best[c], events[c], hostedCompetitions(data, first, hosted[c], color), newcomers, staying, regular),
		}})
	}
	linkSimilarCountries(pages)
	return pages, nil
}

// linkSimilarCountries expects the pages in order of people.
func linkSimilarCountries(pages []*CountryPage) {
	for i, p := range pages {
		from := max(0, min(i-similarCountries/2, len(pages)-similarCountries-1))
		var similar []Link
		for _, other := range pages[from:min(from+similarCountries+1, len(pages))] {
			if other != p {
				similar = append(similar, Link{Path: other.Path, Text: other.Heading, Icon: other.Icon})
			}
		}
		if len(similar) > 0 {
			p.Index = []Group{{ID: "similar", Name: "Countries with a similar number of competitors", Links: similar}}
		}
	}
}

func cubeCards(data *snapshot.Snapshot, first, years int) (speeds, levels []*chart.Chart, err error) {
	speeds, levels = make([]*chart.Chart, len(data.Countries)), make([]*chart.Chart, len(data.Countries))
	cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" })
	if cube < 0 {
		return speeds, levels, nil
	}
	singles := make([][][]int32, len(data.Countries))
	for c := range singles {
		singles[c] = make([][]int32, years)
	}
	for y := range years {
		ranking, err := data.Ranking(cube, snapshot.Single, first+y)
		if err != nil {
			return nil, nil, err
		}
		for c, results := range resultsByCountry(data, ranking, snapshot.Single) {
			singles[c][y] = results
		}
	}
	ranking, err := data.Ranking(cube, snapshot.Average, 0)
	if err != nil {
		return nil, nil, err
	}
	for c, averages := range resultsByCountry(data, ranking, snapshot.Average) {
		speeds[c] = speedLines(data.Events[cube], first, singles[c])
		if speeds[c] != nil {
			build := speeds[c].Localized
			speeds[c] = chart.Localized(func(l locale.Locale) *chart.Chart {
				chart := build(l)
				chart.Note += localUnfinishedYear(l, data)
				return chart
			})
		}
		if len(averages) >= minCountryPeople {
			levels[c] = levelColumns(data.Events[cube], snapshot.Average, averages)
		}
	}
	return speeds, levels, nil
}

func resultsByCountry(data *snapshot.Snapshot, ranking snapshot.Ranking, kind snapshot.Kind) [][]int32 {
	results := make([][]int32, len(data.Countries))
	for i, result := range ranking.Result {
		if ranking.WorldBest(i) {
			c := data.PersonCountry[data.ResultPerson[result]]
			results[c] = append(results[c], data.Values(kind)[result])
		}
	}
	return results
}

func bestEvents(data *snapshot.Snapshot, uses []eventUse) ([]*chart.Chart, error) {
	bars := make([][]chart.Bar, len(data.Countries))
	for i, e := range data.Events {
		if uses[i].recent == 0 {
			continue
		}
		kind, err := UsualKind(data, i)
		if err != nil {
			return nil, err
		}
		ranking, err := data.Ranking(i, kind, 0)
		if err != nil {
			return nil, err
		}
		_, world := data.Page(ranking, kind, snapshot.Region{}, 0, 0)
		all, top := make([]int, len(data.Countries)), make([]int, len(data.Countries))
		position := 0
		for j := range ranking.Result {
			if !ranking.WorldBest(j) {
				continue
			}
			c := ranking.Country(j)
			all[c]++
			if position++; 10*position <= world {
				top[c]++
			}
		}
		for c, n := range all {
			if n < minEventPeople {
				continue
			}
			share := 100 * float64(top[c]) / float64(n)
			text := locale.Percent(share, top[c])
			bars[c] = append(bars[c], chart.Bar{
				Name: e.Name, Value: share, Text: text, Icon: e.ID, Faint: chart.Round(share) < 10,
				Row: []string{locale.FormatCount(top[c]), locale.FormatCount(n)},
			})
		}
	}
	charts := make([]*chart.Chart, len(data.Countries))
	for c, b := range bars {
		if len(b) == 0 {
			continue
		}
		sortBars(b)
		charts[c] = chart.Localized(func(l locale.Locale) *chart.Chart {
			bars := slices.Clone(b)
			for i := range bars {
				p := &bars[i]
				p.Name, p.Text = l.Text(p.Name), l.PercentText(p.Text)
				p.Tip = []string{l.Text("in the best 10% of the world"), l.Text("%s of %s people", l.GroupedCount(p.Row[0]), l.GroupedCount(p.Row[1]))}
			}
			chart := percentChart("Which events are its best?",
				l.Text("Share of this country's competitors in the global top 10% for each event. Pale bars mark shares below the 10% worldwide benchmark."), "", bars)
			chart.Head = l.Labels("Event", "Share", "In the best 10%", "People")
			for i, row := range b {
				chart.Rows[i][1] = row.Text
			}
			return chart
		})
	}
	return charts, nil
}

func countryRegulars(rows []chart.Bar, color string) *chart.Chart {
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		bars := slices.Clone(rows)
		for i := range bars {
			bars[i].Text = l.Count(int(bars[i].Value))
			bars[i].Tip = l.Labels("competitions")
		}
		c := countChart("Who has competed the most?", l.Text("Each competition counts once per person, regardless of the number of events or rounds entered."), color, bars)
		c.Head = l.Labels("Person", "Competitions")
		for i, row := range rows {
			c.Rows[i][1] = row.Text
		}
		return c
	})
}

func regularsByCountry(data *snapshot.Snapshot, competitions []int) [][]chart.Bar {
	var order []int
	for p, n := range competitions {
		if n > 0 {
			order = append(order, p)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return descending(competitions[a], competitions[b]) })
	bars := make([][]chart.Bar, len(data.Countries))
	for _, p := range order {
		if c := data.PersonCountry[p]; len(bars[c]) < MaxBars {
			b := countBar(data.PersonName.At(p), competitions[p], "competitions")
			b.Path = profile(data, p)
			bars[c] = append(bars[c], b)
		}
	}
	return bars
}

func GroupCountries(data *snapshot.Snapshot, pages []*CountryPage) []Group {
	groups := make([]Group, len(data.Continents))
	for i, c := range data.Continents {
		groups[i] = Group{ID: slug(c.Name), Name: c.Name}
	}
	for _, p := range pages {
		g := &groups[p.continent]
		g.Links = append(g.Links, Link{Path: p.Path, Text: p.Heading, Icon: p.Icon})
	}
	for _, g := range groups {
		slices.SortFunc(g.Links, func(a, b Link) int { return cmp.Compare(a.Text, b.Text) })
	}
	return slices.DeleteFunc(groups, func(g Group) bool { return len(g.Links) == 0 })
}

func countryID(name string) string {
	name = strings.NewReplacer("ô", "o", "ü", "u", "ã", "a", "é", "e", "í", "i", "ç", "c", "å", "a").Replace(strings.ToLower(name))
	var id strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			id.WriteRune(r)
		case (r == ' ' || r == '-') && id.Len() > 0 && !strings.HasSuffix(id.String(), "-"):
			id.WriteByte('-')
		}
	}
	return strings.TrimSuffix(id.String(), "-")
}
