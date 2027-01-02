package web

import (
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
)

type menuItem struct {
	Path, Text string
	Groups     []group
	Links      []link
	Quick      []link
	Profiles   group
}

// ID is its anchor in the page of its section, or empty if it is not there.
type group struct {
	ID, Name string
	Links    []link
	More     *link
}

func buildMenu(sections []*section, events []*eventPage, countries []*countryPage, continents []*continentPage) (menu []menuItem, level *link) {
	level = &link{Path: levelPath, Text: profileName}
	for _, s := range sections {
		if s.Name == compareName || s.Path == continentsPath {
			continue
		}
		item := menuItem{Path: s.Path, Text: s.Name}
		switch s.Path {
		case "/events":
			item.Quick = menuCharts(s, link{Path: "popular", Text: "Participation by event"})
			item.Groups = []group{
				{"", "Across events", menuCharts(s,
					link{Path: "debut-events", Text: "Events at a first competition"}, link{Path: "first-entry", Text: "First time in an event"}, link{Path: "together", Text: "Which events go together?"},
					link{Path: "growing", Text: "Growing events"}, link{Path: "failed", Text: "Result reliability"},
					link{Path: "level-map", Text: "Your level in other events"}, link{Path: "faster", Text: "Which events got faster?"}, link{Path: "distance", Text: "Distance from the world best"},
					link{Path: "top-age", Text: "Age of the top 100"}, link{Path: "gap", Text: "Singles vs averages"}), nil},
				{"", "Records and finals", menuCharts(s,
					link{Path: "record-activity", Text: "Records by event"}, link{Path: "record-drought", Text: "Longest-standing records"},
					link{Path: "record-improvement", Text: "Biggest record gains"}, link{Path: "closest-finals", Text: "Closest finals"}, link{Path: "finals-leaders", Text: "First-round leaders"},
					link{Path: "finals-dnf", Text: "DNFs in finals"}), nil},
				{"", "Event profiles", menuEvents(events), nil},
				{"", "Attempt volume", menuCharts(s, link{Path: "solves-by-country", Text: "Attempts by country"}, link{Path: "solves-by-continent", Text: "Attempts by continent"}, link{Path: "solves-by-person", Text: "Attempts by competitor"}), nil},
			}
		case "/countries":
			item.Quick = menuCharts(s, link{Path: "fastest", Text: "Fastest countries"})
			item.Groups = []group{
				{"", "Competitive depth", menuCharts(s, link{Path: "size", Text: "Participation and speed"}, link{Path: "top", Text: "World top 100 by country"}, link{Path: "top-history", Text: "World top 100 over time"}, link{Path: "elite-share", Text: "3x3 elite by continent"}, link{Path: "winning", Text: "Winning average by country"}), nil},
				{"", "Continents", menuContinents(sections, continents), nil},
				{"", "Local participation", menuCharts(s, link{Path: "visitors", Text: "International competitions"}, link{Path: "calendar-balance", Text: "Calendar balance"}, link{Path: "growing", Text: "Growing scenes"}, link{Path: "staying", Text: "Who keeps competing?"}, link{Path: "abroad", Text: "Competing abroad"}, link{Path: "standout-events", Text: "Standout events"}), nil},
			}
			item.Profiles = menuCountries(countries)
		case "/people":
			item.Quick = []link{*level}
			item.Groups = []group{
				{"", "Getting started", menuCharts(s, link{Path: "return-timing", Text: "When newcomers come back"}, link{Path: "debut-return", Text: "Return after debut"}, link{Path: "times", Text: "Competitions per person"}), nil},
				{"", "Performance", menuCharts(s, link{Path: "practice", Text: "Results across visits"}, link{Path: "personal-bests", Text: "Personal bests by experience"}, link{Path: "debut-level", Text: "Progress in two years"}, link{Path: "breaking", Text: "Breaking 20, 15 and 10 seconds"}, link{Path: "comebacks", Text: "Back after two years"}, link{Path: "best-timing", Text: "When the best comes"}, link{Path: "reaching-final", Text: "Getting into the final"}, link{Path: "finals", Text: "First rounds and finals"}, link{Path: "events", Text: "Events per person"}), nil},
				{"", "Career totals", menuCharts(s, link{Path: "podiums", Text: "Reaching a podium"}, link{Path: "competitions", Text: "Most competitions attended"}, link{Path: "records", Text: "World records"}, link{Path: "dnfs", Text: "DNF volume"}), nil},
			}
		case "/trends":
			item.Quick = menuCharts(s, link{Path: "held", Text: "Competitions held"})
			item.Groups = []group{
				{"", "Participation", menuCharts(s, link{Path: "competitors", Text: "New and returning competitors"}, link{Path: "experience", Text: "Experience of the field"}, link{Path: "first-timers", Text: "First-timers per competition"}, link{Path: "visits-per-person", Text: "Visits per competitor"}, link{Path: "staying", Text: "Long-term retention"}), nil},
				{"", "Competition calendar", menuCharts(s, link{Path: "months", Text: "Competitions by month"}, link{Path: "seasonality", Text: "Seasons by continent"}, link{Path: "size", Text: "Competition size"}, link{Path: "events-held", Text: "Events per competition"}), nil},
				{"", "Global reach", menuCharts(s, link{Path: "reach", Text: "Countries represented"}, link{Path: "gender", Text: "Women in competition"}), nil},
			}
		}
		item.Groups = slices.DeleteFunc(item.Groups, func(g group) bool { return len(g.Links) == 0 })
		menu = append(menu, item)
	}
	return append(menu, menuItem{Path: aboutPath, Text: "About",
		Links: []link{
			{Path: aboutPath, Text: "About WCA Analysis"},
			{Path: aboutPath + "#methodology", Text: "Methodology"},
			{Path: "/data-sources", Text: "Data sources"},
		},
		Quick: []link{{Path: "/data-sources", Text: "Data sources"}},
		Groups: []group{
			{"", "Project and data", []link{
				{Path: aboutPath + "#methodology", Text: "Methodology"},
				{Path: aboutPath + "#data", Text: "How we use the WCA export"},
			}, nil},
			{"", "Site policies", []link{
				{Path: "/terms-of-use", Text: "Terms of use"},
				{Path: "/privacy-policy", Text: "Privacy policy"},
			}, nil},
		},
	}), level
}

func (p *profileIndex) menuPeople() group {
	people := group{Name: "Competitor profiles"}
	for _, id := range []string{
		"2012PARK03", "2019WANY36", "2009ZEMD01", "2016KOLA02", "2023GENG02",
		"2021ZAJD03", "2017GARR05", "2014SEBA01", "2015BORR01", "2016CHAP04",
	} {
		if i, ok := p.find(id); ok {
			c := p.person(i)
			people.Links = append(people.Links, link{Path: profilePath + c.ID, Text: withoutLocalName(c.Name), Icon: c.Flag()})
		}
	}
	return people
}

func withoutLocalName(name string) string {
	name, _, _ = strings.Cut(name, " (")
	return name
}

func menuCharts(s *section, links ...link) []link {
	var found []link
	for _, l := range links {
		if slices.ContainsFunc(s.Charts, func(c *chart.Chart) bool { return c.ID == l.Path }) {
			found = append(found, link{Path: s.Path + "#" + l.Path, Text: l.Text})
		}
	}
	return found
}

func menuContinents(sections []*section, pages []*continentPage) []link {
	var links []link
	for _, p := range pages {
		links = append(links, link{Path: p.Path, Text: p.Heading})
	}
	i := slices.IndexFunc(sections, func(s *section) bool { return s.Path == continentsPath })
	if i < 0 {
		return links
	}
	links = append(links, link{Path: continentsPath, Text: "Compare the continents"})
	for _, c := range sections[i].Charts {
		links = append(links, link{Path: continentsPath + "#" + c.ID, Text: c.Name})
	}
	return links
}

func menuEvents(events []*eventPage) []link {
	links := make([]link, 0, len(events))
	for _, p := range events {
		links = append(links, link{Path: p.Path, Text: shortEvent(p.event)})
	}
	return links
}

func menuCountries(countries []*countryPage) group {
	profiles := group{Name: "Country profiles"}
	for _, slug := range []string{
		"china", "united-states", "poland", "australia", "canada",
		"philippines", "united-kingdom", "india", "mexico", "brazil",
	} {
		for _, p := range countries {
			if p.Path == "/countries/"+slug {
				profiles.Links = append(profiles.Links, link{Path: p.Path, Text: p.Heading, Icon: p.Icon})
			}
		}
	}
	return profiles
}

func buildFooter(menu []menuItem, events []*eventPage) []group {
	explore, main, about := group{Name: "Explore"}, group{Name: "Main events"}, group{Name: "About"}
	for _, item := range menu {
		if item.Path == aboutPath {
			about.Links = item.Links
			continue
		}
		explore.Links = append(explore.Links, link{Path: item.Path, Text: item.Text})
	}
	for _, id := range featuredEvents {
		for _, p := range events {
			if p.event.ID == id {
				main.Links = append(main.Links, link{Path: p.Path, Text: shortEvent(p.event)})
			}
		}
	}
	return slices.DeleteFunc([]group{explore, main, about}, func(g group) bool { return len(g.Links) == 0 })
}
