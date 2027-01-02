package web

import (
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// content is what the site says about one export, before choosing a language.
type content struct {
	homes      map[string]*analysis.Home
	fastest    []*analysis.Fastest
	sections   []*analysis.Section
	events     []*analysis.EventPage
	countries  []*analysis.CountryPage
	continents []*analysis.ContinentPage
	profiles   *analysis.ProfileIndex
	visits     []int // competitions of each person

	menu   []menuItem
	level  *analysis.Link
	footer []analysis.Group
}

func buildContent(data *snapshot.Snapshot) (*content, error) {
	c := &content{}
	var err error
	if c.fastest, err = analysis.BuildFastest(data); err != nil {
		return nil, err
	}
	lead, err := leadCountries(data, c.fastest)
	if err != nil {
		return nil, err
	}
	uses := analysis.EventUses(data)
	byCompetition := analysis.ResultsByCompetition(data)
	visits, sizes := analysis.CountAttendance(data, byCompetition)
	c.visits = visits
	if c.sections, err = analysis.BuildSections(data, lead, uses, visits, sizes); err != nil {
		return nil, err
	}
	if err := analysis.AddFindings(c.sections, data, byCompetition); err != nil {
		return nil, err
	}
	if c.events, err = analysis.BuildEventPages(data, uses, c.fastest); err != nil {
		return nil, err
	}
	if c.countries, err = analysis.BuildCountryPages(data, uses, visits, sizes); err != nil {
		return nil, err
	}
	if c.continents, err = analysis.BuildContinentPages(data, uses, visits, sizes); err != nil {
		return nil, err
	}
	analysis.LinkContinents(data, c.continents, c.countries, c.sections)
	c.nameCharts()
	if c.profiles, err = analysis.NewProfileIndex(data); err != nil {
		return nil, fmt.Errorf("build profile index: %w", err)
	}
	c.profiles.Roster = analysis.NewCompetitionRoster(data, byCompetition, sizes)
	c.buildNavigation()

	// The menu lists only the main sections.
	levels, err := analysis.MoreLevelPages(data, c.sections, c.events)
	if err != nil {
		return nil, err
	}
	c.sections = append(c.sections, levels...)
	if c.homes, err = analysis.BuildHomes(data, byCompetition, c.highlights()); err != nil {
		return nil, err
	}
	c.homes["/"].AddSectionCharts(c.sections)
	for _, f := range c.fastest {
		f.Scatter = analysis.CountryScatter(data, f, nil)
	}
	c.indexSections(data)
	return c, nil
}

// leadCountries gives the comparison of countries that stands for all of them: 3x3x3 when there is one.
func leadCountries(data *snapshot.Snapshot, fastest []*analysis.Fastest) (*analysis.Fastest, error) {
	if cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" }); cube >= 0 {
		kind, err := analysis.UsualKind(data, cube)
		if err != nil {
			return nil, err
		}
		if f := analysis.FastestFor(fastest, "333", kind); f != nil {
			return f, nil
		}
	}
	if len(fastest) == 0 {
		return nil, nil
	}
	return fastest[0], nil
}

func (c *content) nameCharts() {
	for _, p := range c.events {
		p.NameCharts()
	}
	for _, p := range c.countries {
		p.NameCharts()
	}
	for _, p := range c.continents {
		p.NameCharts()
	}
}

func (c *content) buildNavigation() {
	c.menu, c.level = buildMenu(c.sections, c.events, c.countries, c.continents)
	c.footer = buildFooter(c.menu, c.events)
	for i := range c.menu {
		if c.menu[i].Path == "/people" {
			c.menu[i].Profiles = c.profiles.MenuPeople()
		}
	}
}

func (c *content) highlights() (highlights []analysis.Highlight) {
	for _, feature := range []struct {
		section, id, title, description string
	}{
		{"/people", "return-timing", "After the first competition", "See how the share of newcomers who return changes over the first 90 days."},
		{"/trends", "seasonality", "The competition calendar", "Find the busiest months in each continent."},
	} {
		for _, s := range c.sections {
			if s.Path == feature.section && slices.ContainsFunc(s.Charts, func(c *chart.Chart) bool { return c.ID == feature.id }) {
				highlights = append(highlights, analysis.Highlight{Path: s.Path + "#" + feature.id, Title: feature.title, Text: feature.description})
			}
		}
	}
	return highlights
}

func (c *content) indexSections(data *snapshot.Snapshot) {
	for _, s := range c.sections {
		switch s.Path {
		case "/events":
			s.Index = analysis.GroupEvents(c.events)
		case "/countries":
			s.Index = analysis.GroupCountries(data, c.countries)
		}
		if len(s.Pills) == 0 {
			for _, g := range s.Index {
				s.Pills = append(s.Pills, analysis.Link{Path: "#" + g.ID, Text: g.Name})
			}
		}
	}
}

func (c *content) canCompare() bool {
	return slices.ContainsFunc(c.sections, func(s *analysis.Section) bool { return s.Path == analysis.ComparePath })
}

// iconPaths gives the page of each event and country by its icon, to link the bars of the charts.
func (c *content) iconPaths() map[string]string {
	paths := map[string]string{}
	for _, p := range c.events {
		paths[p.Icon] = p.Path
	}
	for _, p := range c.countries {
		paths[p.Icon] = p.Path
	}
	return paths
}
