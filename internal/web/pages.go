package web

import (
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type page struct {
	Title       string
	Description string
	Version     string
	Canonical   string // path, empty when the page does not exist
	Site        string
	Language    string
	Languages   []languageLink
	NoIndex     bool
	ExportDate  string
	Home        *analysis.Home
	Countries   *analysis.Fastest
	Charts      *analysis.Section
	Profile     *analysis.ProfileView
	About       bool
	Legal       string
	Shared      *chart.Chart // the one that the link is about, if any
	Share       shareTags
	Operator    Operator

	Section string
	Parent  *analysis.Link
	Menu    []menuItem
	Level   *analysis.Link
	Footer  []analysis.Group

	metadata func(locale.Locale) (string, string)
}

func (p page) charts() []*chart.Chart {
	switch {
	case p.Home != nil:
		charts := slices.Clone(p.Home.Cards)
		for _, topic := range p.Home.Analysis {
			charts = append(charts, topic.Charts...)
		}
		return charts
	case p.Countries != nil:
		return analysis.Present(p.Countries.Chart, p.Countries.Scatter)
	case p.Charts != nil:
		return slices.Concat(p.Charts.Cards, p.Charts.Charts)
	}
	return nil
}

// described gives the page its English title and description. The other languages ask for theirs.
func (p page) described(metadata func(locale.Locale) (title, description string)) page {
	p.Title, p.Description = metadata(locale.Locale{Tag: "en"})
	p.metadata = metadata
	return p
}

// pages lists every page that is the same for everyone.
func (c *content) pages() []page {
	return slices.Concat(c.textPages(), c.homePages(), c.fastestPages(), c.sectionPages(), c.eventPages(), c.countryPages(), c.continentPages())
}

func (c *content) textPages() []page {
	return []page{
		{Title: analysis.ProfileName, Canonical: analysis.LevelPath, Description: "Look up a WCA ID to see how a competitor's results compare with the world and how their times have changed.", Section: analysis.ProfileName, Profile: &analysis.ProfileView{Examples: c.profiles.Examples(), Compare: c.canCompare()}},
		{Title: "About", Canonical: analysis.AboutPath, Description: "Learn how WCA Analysis turns official speedcubing results into independent comparisons, distributions and trends.", Section: "About", About: true},
		{Title: "Terms of use", Canonical: "/terms-of-use", Description: "Read the terms for using and sharing charts and data from WCA Analysis.", Section: "About", Legal: "terms"},
		{Title: "Data sources", Canonical: "/data-sources", Description: "See which WCA results export powers the charts, what it contains, and how to credit the source.", Section: "About", Legal: "data"},
		{Title: "Privacy policy", Canonical: "/privacy-policy", Description: "See how WCA Analysis handles visitor and public competition data, and how to request a correction or removal.", Section: "About", Legal: "privacy"},
	}
}

func (c *content) homePages() (pages []page) {
	for address, h := range c.homes {
		pages = append(pages, page{Canonical: address, Home: h}.described(func(l locale.Locale) (string, string) {
			if h.Year != 0 {
				return l.Text("%d speedcubing statistics", h.Year), h.Describe(l)
			}
			return l.Text("Speedcubing statistics and charts"), h.Describe(l)
		}))
	}
	return pages
}

func (c *content) fastestPages() (pages []page) {
	for _, f := range c.fastest {
		pages = append(pages, page{Canonical: f.Path, Section: "Countries", Countries: f}.described(func(l locale.Locale) (string, string) {
			name, kind := analysis.EventInSentence(l, f.WCAEvent), l.Text(analysis.KindName(f.Kind))
			return l.Text("Fastest countries in %s, by %s", name, kind),
				l.Text("Compare countries in %s using the median of their top %d competitors' best %s results, not just the fastest person.", name, f.Group, kind)
		}))
	}
	return pages
}

func (c *content) sectionPages() (pages []page) {
	for _, s := range c.sections {
		pages = append(pages, page{Title: s.Heading, Description: s.Intro, Canonical: s.Path, Section: s.Name, Charts: s})
	}
	return pages
}

func (c *content) eventPages() (pages []page) {
	for _, p := range c.events {
		pages = append(pages, page{Canonical: p.Path, Section: p.Name, Charts: &p.Section}.described(func(l locale.Locale) (string, string) {
			if p.Event.ID == "333" && p.Distributions != nil && p.Distributions.Kind == snapshot.Average {
				return l.Text("3x3 speedcubing statistics: times and percentiles"),
					l.Text("See how 3x3 speedcubing times are distributed in official WCA competitions, how rare a sub-10 average is, and how participation has changed.")
			}
			name := l.Text(p.Event.Name)
			return l.Text("%s statistics", name),
				l.Text("Explore %s competition results, participation and valid attempt counts from the official WCA export.", name)
		}))
	}
	return pages
}

func (c *content) countryPages() (pages []page) {
	for _, p := range c.countries {
		pages = append(pages, page{Canonical: p.Path, Section: p.Name, Charts: &p.Section}.described(func(l locale.Locale) (string, string) {
			name := l.Region(p.Icon, p.Heading)
			return l.Text("%s speedcubing statistics", name),
				l.Text("Explore speedcubing in %s: see who competes, which events they enter and how participation changes, using official WCA results.", name)
		}))
	}
	return pages
}

func (c *content) continentPages() (pages []page) {
	for _, p := range c.continents {
		pages = append(pages, page{Canonical: p.Path, Section: p.Name, Charts: &p.Section}.described(func(l locale.Locale) (string, string) {
			name := l.Text(p.Heading)
			return l.Text("%s speedcubing statistics", name),
				l.Text("%s: the fastest speedcubers, the competitors of each country and the best result in every event, from official WCA results.", name)
		}))
	}
	return pages
}

// keepTranslated leaves in each language only the addresses that exist with this data.
func keepTranslated(locales []locale.Locale, pages []page) {
	for _, l := range locales[1:] {
		if l.Translated["/countries/*"] {
			for _, p := range pages {
				if strings.HasPrefix(p.Canonical, "/countries/") {
					l.Translated[p.Canonical] = true
				}
			}
		}
		for address := range l.Translated {
			if !slices.ContainsFunc(pages, func(p page) bool { return p.Canonical == address }) {
				delete(l.Translated, address)
			}
		}
	}
}
