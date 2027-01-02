package analysis

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	continentLeaders      = 10
	minContinentCountries = 3
)

type ContinentPage struct {
	Section
	continent int
}

// People count for their current country, except in the charts of best results.
func BuildContinentPages(data *snapshot.Snapshot, uses []eventUse, competitions, sizes []int) ([]*ContinentPage, error) {
	first, years := chartYears(data)
	if len(years) == 0 {
		return nil, nil
	}
	total, byCountry := 0, make([]int, len(data.Countries))
	people, countries, held := make([]int, len(data.Continents)), make([]int, len(data.Continents)), make([]int, len(data.Continents))
	active, hosted := make([][]int, len(data.Continents)), make([][]int, len(data.Continents))
	for i := range data.Continents {
		active[i], hosted[i] = make([]int, len(years)), make([]int, len(years))
	}
	for p, competed := range peopleByYear(data, 0, len(data.ResultPerson), first) {
		if competitions[p] > 0 {
			c := personContinent(data, p)
			total++
			people[c]++
			byCountry[data.PersonCountry[p]]++
			addYears(active[c], competed)
		}
	}
	for c, n := range byCountry {
		if n > 0 {
			countries[data.Countries[c].Continent]++
		}
	}
	for host, counts := range competitionsByCountry(data, first, len(years), sizes) {
		c := data.Countries[host].Continent
		for y, n := range counts {
			hosted[c][y] += n
		}
	}
	for i, host := range data.CompetitionCountry {
		if sizes[i] > 0 {
			held[data.Countries[host].Continent]++
		}
	}
	events, err := eventShares(data, uses, people, total, func(person int) int { return personContinent(data, person) },
		"For each active event, the share of this continent's competitors with a valid single. The worldwide share provides a reference for the same event.", "Continent share",
		func(i int) (string, func(locale.Locale) string) {
			name := data.Continents[i].Name
			return slug(name), func(l locale.Locale) string { return l.Text(name) }
		})
	if err != nil {
		return nil, err
	}
	bests, err := continentBests(data, uses)
	if err != nil {
		return nil, err
	}
	cube, err := continentCube(data)
	if err != nil {
		return nil, err
	}

	var pages []*ContinentPage
	for i, continent := range data.Continents {
		n := people[i]
		if n < minSample {
			continue
		}
		share := 100 * float64(n) / float64(total)
		intro := func(l locale.Locale) (string, string) {
			return l.Text(continent.Name), l.Text("%s people from %s countries have competed, %s of the world. Its countries have held %s competitions.",
				l.Count(n), l.Count(countries[i]), l.Percentage(share, n), l.Count(held[i]))
		}
		heading, description := intro(locale.Locale{Tag: "en"})
		p := &ContinentPage{continent: i, Section: Section{
			Path: "/countries/" + slug(continent.Name), Name: "Countries", Heading: heading, Intro: description, Introduction: intro,
			Cards: Present(cube[i].level,
				continentYears(data, "growth", "Growth", "Annual participation across all events. Each competitor counts once per year.", "green", first, active[i], "People"),
				continentYears(data, "held", "Competitions", "Annual count of competitions with published results, assigned to the host country rather than the countries competitors represented.", "blue", first, hosted[i], "Competitions")),
		}}
		p.add("fastest-people", "Fastest people", cube[i].people)
		p.add("fastest-countries", "Fastest countries", cube[i].countries)
		p.add("competitors", "Competitors by country", countryCompetitors(data, i, byCountry, n))
		p.add("best-results", "Best results", bests[i])
		p.add("events", "Events people compete in", events[i])
		for _, c := range p.Charts {
			c.Color = slug(continent.Name)
		}
		pages = append(pages, p)
	}
	return pages, nil
}

func continentYears(data *snapshot.Snapshot, id, title, note, color string, first int, counts []int, unit string) *chart.Chart {
	from := slices.IndexFunc(counts, func(n int) bool { return n > 0 })
	if from < 0 {
		return nil
	}
	return yearCard(data, id, title, func(l locale.Locale) string { return l.Text(note) }, color, first+from, counts[from:], unit)
}

type cubeCharts struct{ level, people, countries *chart.Chart }

func continentCube(data *snapshot.Snapshot) ([]cubeCharts, error) {
	charts := make([]cubeCharts, len(data.Continents))
	cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" })
	if cube < 0 {
		return charts, nil
	}
	ranking, err := data.Ranking(cube, snapshot.Average, 0)
	if err != nil {
		return nil, err
	}
	averages := make([][]int32, len(data.Continents))
	for i, r := range ranking.Result {
		if ranking.WorldBest(i) {
			c := personContinent(data, int(data.ResultPerson[r]))
			averages[c] = append(averages[c], data.ResultAverage[r])
		}
	}
	for i := range charts {
		if len(averages[i]) >= minSample {
			charts[i].level = levelColumns(data.Events[cube], snapshot.Average, averages[i])
		}
		charts[i].people = fastestPeople(data, cube, ranking, i)
		group, countries := compareCountries(data, ranking, snapshot.Average, minContinentCountries, func(c snapshot.Country) bool { return c.Continent == i })
		if len(countries) >= minContinentCountries {
			charts[i].countries = fastestOfContinent(data, &Fastest{WCAEvent: data.Events[cube], Kind: snapshot.Average, Group: group, countries: countries})
		}
	}
	return charts, nil
}

func fastestPeople(data *snapshot.Snapshot, event int, ranking snapshot.Ranking, continent int) *chart.Chart {
	entries, total := data.Page(ranking, snapshot.Average, snapshot.InContinent(continent), 0, MaxBars)
	if total < continentLeaders {
		return nil
	}
	entries = slices.DeleteFunc(entries, func(e snapshot.Entry) bool { return e.Rank > continentLeaders })
	slowest := float64(data.ResultAverage[entries[len(entries)-1].Result])
	s := scaleOf(data.Events[event], snapshot.Average, slowest)
	fastest, last := s.Value(float64(data.ResultAverage[entries[0].Result])), s.Value(slowest)
	step := chart.AxisStep(last - fastest)
	low, high := math.Floor(fastest/step)*step, math.Ceil(last/step)*step
	if low == high {
		high += step
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var rows []chart.DotRow
		for _, e := range entries {
			person, country := data.ResultPerson[e.Result], data.Countries[data.ResultCountry[e.Result]]
			value, name := s.Value(float64(data.ResultAverage[e.Result])), l.Region(country.ISO2, country.Name)
			rows = append(rows, chart.DotRow{Name: locale.WithoutLocalName(data.PersonName.At(int(person))), Icon: strings.ToLower(country.ISO2), Path: ProfilePath + string(data.PersonID[person][:]),
				From: fastest, To: value, Text: l.Decimal(s.Text(value)), Tip: []string{l.Text("average"), name}, Row: []string{name}})
		}
		c := chart.DotRows("Who are its fastest people?",
			l.Text("The %d best 3x3 averages by different people representing one of its countries, in %s. Anyone tied with the last is included. The lines show how far each one is from the fastest, and each row leads to a Cubing Profile.", continentLeaders, l.Text(s.Name)),
			rows, low, high, step, func(v float64) string { return l.Decimal(s.Text(v)) }, nil)
		c.Head = l.Labels("Person", "Average", "Country")
		for i, r := range rows {
			c.Rows[i][1] = s.Text(r.To)
		}
		return c
	})
}

func fastestOfContinent(data *snapshot.Snapshot, f *Fastest) *chart.Chart {
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		c := f.localizedBars(data, l)
		c.Title, c.Legend = "Which countries are the fastest?", nil
		return c
	})
}

func countryCompetitors(data *snapshot.Snapshot, continent int, people []int, total int) *chart.Chart {
	var countries []int
	for i, n := range people {
		if data.Countries[i].Continent == continent && n > 0 {
			countries = append(countries, i)
		}
	}
	if len(countries) < 2 {
		return nil
	}
	slices.SortStableFunc(countries, func(a, b int) int { return descending(people[a], people[b]) })
	shown := countries
	if len(countries) > MaxBars {
		shown = countries[:MaxBars-1]
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		item := func(name string, n int) chart.BlockItem {
			return chart.BlockItem{Name: name, Text: l.Count(n), Value: float64(n),
				Tip: []string{l.Text("people"), l.Text("%s of the continent", l.Percentage(100*float64(n)/float64(total), n))}}
		}
		var items []chart.BlockItem
		var rows [][]string
		rest := total
		for i, c := range countries {
			country, n := data.Countries[c], people[c]
			name := l.Region(country.ISO2, country.Name)
			rows = append(rows, []string{name, locale.FormatCount(n), locale.Percent(100*float64(n)/float64(total), n)})
			if i < len(shown) {
				b := item(name, n)
				b.Icon = strings.ToLower(country.ISO2)
				items = append(items, b)
				rest -= n
			}
		}
		if rest > 0 {
			b := item(l.Text("%d other countries", len(countries)-len(shown)), rest)
			b.Color = "world"
			items = append(items, b)
		}
		c := chart.Blocks("How many competitors does each country have?",
			l.Text("Everyone who has competed, counted for the country they represent today. The size of each block is its share of the continent."), items)
		c.Head, c.Rows = l.Labels("Country", "People", "Share"), rows
		return c
	})
}

type continentBest struct {
	event        snapshot.Event
	kind         snapshot.Kind
	share        float64 // of the best in the world
	value, world int32
	results      []uint32 // several when they are tied
}

func continentBests(data *snapshot.Snapshot, uses []eventUse) ([]*chart.Chart, error) {
	bests := make([][]continentBest, len(data.Continents))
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
		values, found := data.Values(kind), make([]continentBest, len(data.Continents))
		for j, r := range ranking.Result {
			b := &found[data.Countries[ranking.Country(j)].Continent]
			if ranking.ContinentBest(j) && (len(b.results) == 0 || values[r] == b.value) {
				b.value, b.results = values[r], append(b.results, r)
			}
		}
		for c, b := range found {
			if len(b.results) == 0 {
				continue
			}
			b.event, b.kind, b.world = e, kind, values[ranking.Result[0]]
			s := scaleOf(e, kind, float64(b.value))
			best, world := s.Value(float64(b.value)), s.Value(float64(b.world))
			if e.Format == "multi" {
				best, world = world, best
			}
			b.share = 100 * world / best
			if b.value != b.world {
				b.share = min(b.share, 99.9) // 100% is only for the best in the world
			}
			bests[c] = append(bests[c], b)
		}
	}
	charts := make([]*chart.Chart, len(data.Continents))
	for c, rows := range bests {
		if len(rows) == 0 {
			continue
		}
		slices.SortStableFunc(rows, func(a, b continentBest) int { return cmp.Compare(b.share, a.share) })
		charts[c] = chart.Localized(func(l locale.Locale) *chart.Chart { return continentBestsChart(l, data, rows) })
	}
	return charts, nil
}

func continentBestsChart(l locale.Locale, data *snapshot.Snapshot, rows []continentBest) *chart.Chart {
	var bars []chart.Bar
	for _, b := range rows {
		var people, countries []string
		for _, r := range b.results {
			country := data.Countries[data.ResultCountry[r]]
			people = append(people, locale.WithoutLocalName(data.PersonName.At(int(data.ResultPerson[r]))))
			countries = append(countries, l.Region(country.ISO2, country.Name))
		}
		holders, kind := strings.Join(people, ", "), l.Text(KindName(b.kind))
		bars = append(bars, chart.Bar{Name: factEvent(b.event) + " · " + holders, Value: b.share, Text: l.PercentText(fmt.Sprintf("%.1f%%", b.share)), Icon: b.event.ID,
			Path: ProfilePath + string(data.PersonID[data.ResultPerson[b.results[0]]][:]),
			Tip:  []string{profileResult(l, b.event, b.kind, b.value), kind},
			Row: []string{profileCSVResult(l, b.event, b.kind, b.value), kind, holders, strings.Join(countries, ", "),
				profileCSVResult(l, b.event, b.kind, b.world)}})
	}
	c := percentChart("How close are its best results to the world's best?",
		l.Text("The best result of the continent in each active event, compared with the world's best: 100% means that they are the same result. Times and moves divide the world's best by the continent's, and Multi-Blind divides the points. Each bar leads to the profile of the person who holds it."), "", bars)
	c.Head = l.Labels("Event", "Share of the world's best", "Result", "Type", "Person", "Country", "World best")
	for i, b := range rows {
		c.Rows[i][0], c.Rows[i][1] = l.Text(b.event.Name), fmt.Sprintf("%.1f%%", b.share)
	}
	return c
}

func LinkContinents(data *snapshot.Snapshot, pages []*ContinentPage, countries []*CountryPage, sections []*Section) {
	compare := slices.IndexFunc(sections, func(s *Section) bool { return s.Path == ContinentsPath })
	selector := func(current string) []Link {
		var links []Link
		if compare >= 0 {
			links = append(links, Link{Path: ContinentsPath, Text: "All continents", Current: current == ContinentsPath})
		}
		for _, p := range pages {
			links = append(links, Link{Path: p.Path, Text: p.Heading, Current: current == p.Path})
		}
		return links
	}
	if len(pages) > 0 {
		for _, s := range sections {
			if s.Path == "/countries" || s.Path == ContinentsPath {
				s.Pills = selector(s.Path)
			}
		}
	}
	groups := GroupCountries(data, countries)
	for _, p := range pages {
		p.Pills = selector(p.Path)
		for _, g := range groups {
			if g.ID == slug(p.Heading) {
				p.Index = []Group{{ID: "country-profiles", Name: "Country profiles", Links: g.Links}}
			}
		}
		for _, c := range countries {
			if c.continent == p.continent {
				c.Index = append([]Group{{ID: "continent", Name: "Continent", Links: []Link{{Path: p.Path, Text: p.Heading}}}}, c.Index...)
			}
		}
	}
}
