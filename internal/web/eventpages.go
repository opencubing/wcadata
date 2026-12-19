package web

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// eventPage is the page of one event that is still held.
type eventPage struct {
	section
	event snapshot.Event
}

// families group the events in the menu. Those that are in none go to the last.
var families = []struct {
	id, name string
	events   []string
}{
	{"cubes", "Cubes", []string{"222", "333", "444", "555", "666", "777"}},
	{"blindfolded", "Blindfolded", []string{"333bf", "444bf", "555bf", "333mbf"}},
	{"variants", "3x3x3 variants", []string{"333oh", "333fm"}},
	{"puzzles", "Other puzzles", nil},
}

// buildEventPages returns a page for each event with recent results.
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
			for _, f := range countries {
				if f.event.ID == e.ID && (top.More == nil || f.kind == snapshot.Average) {
					top.More = &link{Path: f.Path, Text: "Compare all countries"}
				}
			}
		}
		ranking, err := data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return nil, err
		}
		_, people := data.Page(ranking, snapshot.Single, snapshot.Region{}, 0, 0)
		pages = append(pages, &eventPage{event: e, section: section{
			Path: "/events/" + e.ID, Name: "Events", Heading: e.Name,
			Intro:  fmt.Sprintf("%s people have an official result, and %s competed in the last 12 months.", formatCount(people), formatCount(uses[i].recent)),
			Cards:  present(speed, level, growthChart(data, i)),
			Charts: present(top, practice(data, i), slowerFinals(data, i)),
		}})
	}
	for _, p := range pages {
		for _, to := range pages {
			p.Pills = append(p.Pills, link{Path: to.Path, Text: cmp.Or(shortNames[to.event.ID], shortEvent(to.event)), Title: to.event.Name, Current: to == p})
		}
	}
	return pages, nil
}

// groupEvents lists the pages of the events by family.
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
		groups[family].Links = append(groups[family].Links, link{Path: p.Path, Text: shortEvent(p.event)})
	}
	return slices.DeleteFunc(groups, func(g group) bool { return len(g.Links) == 0 })
}

// present returns the charts that could be drawn.
func present(charts ...*chart) []*chart {
	return slices.DeleteFunc(charts, func(c *chart) bool { return c == nil })
}
