package web

import (
	"slices"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type menuItem struct {
	Path, Text string
	Groups     []group
	Links      []link
}

// ID is its anchor in the page of its section, or empty if it is not there.
type group struct {
	ID, Name string
	Links    []link
	More     *link
}

func buildMenu(data *snapshot.Snapshot, sections []*section, events []*eventPage, countries []*countryPage) (menu []menuItem, level *link) {
	for _, s := range sections {
		if s.Path == levelPath {
			level = &link{Path: s.Path, Text: s.Name}
			continue
		}
		var charts []link
		for _, c := range s.Charts {
			charts = append(charts, link{Path: s.Path + "#" + c.ID, Text: c.Name})
		}
		item := menuItem{Path: s.Path, Text: s.Name}
		switch s.Path {
		case "/events":
			item.Groups = append(groupEvents(events), group{Name: "Compare events", Links: charts})
		case "/countries":
			item.Groups = slices.Concat([]group{{Name: "Compare countries", Links: charts}}, groupCountries(data, countries, menuCountries))
		default:
			item.Links = charts
		}
		menu = append(menu, item)
	}
	return append(menu, menuItem{Path: aboutPath, Text: "About", Links: []link{
		{Path: aboutPath, Text: "About WCA Analysis"},
		{Path: aboutPath + "#methodology", Text: "Methodology"},
		{Path: aboutPath + "#data", Text: "Data"},
	}}), level
}
