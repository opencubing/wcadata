package web

import (
	"cmp"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type eventPage struct {
	section
	event         snapshot.Event
	distributions *timeDistributions
}

// Events in none of them go to the last.
var families = []struct {
	id, name string
	events   []string
}{
	{"cubes", "Cubes", []string{"222", "333", "444", "555", "666", "777"}},
	{"blindfolded", "Blindfolded", []string{"333bf", "444bf", "555bf", "333mbf"}},
	{"variants", "3x3x3 variants", []string{"333oh", "333fm"}},
	{"puzzles", "Other puzzles", nil},
}

func buildEventPages(data *snapshot.Snapshot, uses []eventUse, countries []*fastest) ([]*eventPage, error) {
	var pages []*eventPage
	for i, e := range data.Events {
		if uses[i].recent == 0 {
			continue
		}
		speed, err := speedChart(data, i)
		if err != nil {
			return nil, err
		}
		level, err := levelChart(data, i)
		if err != nil {
			return nil, err
		}
		top, err := topCountries(data, i)
		if err != nil {
			return nil, err
		}
		if top != nil {
			top.ID, top.Name = "top", "World top 100"
		}
		ranking, err := data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return nil, err
		}
		barriersChart, err := barriers(data, i)
		if err != nil {
			return nil, err
		}
		kind, err := usualKind(data, i)
		if err != nil {
			return nil, err
		}
		_, people := data.Page(ranking, snapshot.Single, snapshot.Region{}, 0, 0)
		fastest := fastestFor(countries, e.ID, kind)
		var more *link
		if fastest != nil {
			more = &link{Path: fastest.Path, Text: "Compare the fastest countries in this event"}
		}
		practiceChart, finals := practice(data, i), slowerFinals(data, i)
		var distributions *timeDistributions
		var distribution *chart.Chart
		if e.Format == "time" {
			distributions, err = buildTimeDistributions(data, i, kind)
			if err != nil {
				return nil, err
			}
			if distributions != nil {
				bounds := distributions.bounds
				distribution = chart.Localized(func(l locale.Locale) *chart.Chart { return distributions.chart(bounds, l) })
				distribution.Range = &chart.Range{YearSpan: bounds, Event: e.ID}
				for _, year := range landingYears {
					if year >= bounds.First && year <= bounds.Last {
						distribution.Range.Presets = append(distribution.Range.Presets, year)
					}
				}
			}
		}
		if practiceChart != nil {
			practiceChart.ID, practiceChart.Name = "practice", "Practice"
			if barriersChart != nil {
				barriersChart.More = &chart.Link{Path: "#practice", Text: "Compare results across competition visits"}
			}
		}
		if finals != nil {
			finals.ID, finals.Name = "finals", "Finals"
		}
		winning, err := winningAverage(data, i)
		if err != nil {
			return nil, err
		}
		if winning != nil {
			winning.ID, winning.Name = "winning", "Winning average"
		}
		bests, err := personalBests(data, i)
		if err != nil {
			return nil, err
		}
		if bests != nil {
			bests.ID, bests.Name = "personal-bests", "Personal bests"
		}
		recent := uses[i].recent
		intro := func(l locale.Locale) (string, string) {
			return l.Text(e.Name), l.Text("%s people have an official result, and %s competed in the last 12 months.", l.Count(people), l.Count(recent))
		}
		heading, description := intro(locale.Locale{Tag: "en"})
		pages = append(pages, &eventPage{event: e, distributions: distributions, section: section{
			Path: "/events/" + e.ID, Name: "Events", Icon: e.ID,
			Heading: heading, Intro: description, introduction: intro,
			Cards:  present(speed, level, growthChart(data, i)),
			Charts: append(present(barriersChart, distribution, recordHistory(data, i), top, countryScatter(data, fastest, nil), winning, practiceChart, bests, finals), eventSolves(data, i)...),
			More:   more,
		}})
	}
	for _, p := range pages {
		for _, to := range pages {
			p.Pills = append(p.Pills, link{Path: to.Path, Text: cmp.Or(shortNames[to.event.ID], shortEvent(to.event)), Title: to.event.Name, Current: to == p})
		}
	}
	return pages, nil
}

func groupEvents(pages []*eventPage) []group {
	groups := make([]group, len(families))
	for i, f := range families {
		groups[i] = group{ID: f.id, Name: f.name}
	}
	for _, p := range pages {
		family := len(families) - 1
		for i, f := range families {
			if slices.Contains(f.events, p.event.ID) {
				family = i
			}
		}
		groups[family].Links = append(groups[family].Links, link{Path: p.Path, Text: shortEvent(p.event), Icon: p.Icon})
	}
	return slices.DeleteFunc(groups, func(g group) bool { return len(g.Links) == 0 })
}

func present(charts ...*chart.Chart) []*chart.Chart {
	return slices.DeleteFunc(charts, func(c *chart.Chart) bool { return c == nil })
}
