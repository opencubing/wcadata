package web

import "slices"

type menuItem struct {
	Path, Text, Intro, Planned string
	Groups                     []group
	Links                      []link
}

// ID is its anchor in the page of its section, or empty if it is not there.
type group struct {
	ID, Name string
	Links    []link
	More     *link
}

func buildMenu(sections []*section, events []*eventPage, countries []*countryPage) (menu []menuItem, level *link) {
	level = &link{Path: levelPath, Text: profileName}
	for _, s := range sections {
		if s.Name == compareName {
			continue
		}
		item := menuItem{Path: s.Path, Text: s.Name}
		switch s.Path {
		case "/events":
			item.Intro = "Compare participation, speed and reliability across official events."
			item.Planned = "Round-by-round progression"
			item.Groups = []group{
				{"", "Across events", menuCharts(s, link{Path: "popular", Text: "Participation by event"}, link{Path: "together", Text: "Which events go together?"}, link{Path: "failed", Text: "Result reliability"}), nil},
				{"", "Event profiles", menuEvents(events), nil},
			}
		case "/countries":
			item.Intro = "Compare the depth of local scenes and where they compete."
			item.Planned = "Regional competition eras"
			item.Groups = []group{
				{"", "Across countries", menuCharts(s, link{Path: "size", Text: "Participation and speed"}, link{Path: "top-history", Text: "World top 100 over time"}, link{Path: "calendar-balance", Text: "Calendar balance"}), nil},
				{"", "Country profiles", menuCountryProfiles(countries), nil},
			}
		case "/people":
			item.Intro = "Follow the competitor journey, from first entry to repeat visits."
			item.Groups = []group{
				{"", "Getting started", menuCharts(s, link{Path: "return-timing", Text: "When newcomers come back"}, link{Path: "debut-return", Text: "Return after debut"}, link{Path: "times", Text: "Competitions per person"}), nil},
				{"", "Performance", menuCharts(s, link{Path: "practice", Text: "Results across visits"}, link{Path: "finals", Text: "First rounds and finals"}, link{Path: "records", Text: "World records"}), nil},
			}
		case "/trends":
			item.Intro = "See how turnout and the competition calendar change over time."
			item.Groups = []group{
				{"", "Participation", menuCharts(s, link{Path: "competitors", Text: "New and returning competitors"}, link{Path: "visits-per-person", Text: "Visits per competitor"}, link{Path: "reach", Text: "Countries represented"}), nil},
				{"", "Calendar", menuCharts(s, link{Path: "seasonality", Text: "Seasons by continent"}, link{Path: "held", Text: "Competitions held"}, link{Path: "size", Text: "Competition size"}), nil},
			}
		}
		menu = append(menu, item)
	}
	return append(menu, menuItem{Path: aboutPath, Text: "About", Links: []link{
		{Path: aboutPath, Text: "About WCA Analysis"},
		{Path: aboutPath + "#methodology", Text: "Methodology"},
		{Path: "/data-sources", Text: "Data sources"},
	}}), level
}

func menuCharts(s *section, links ...link) []link {
	var found []link
	for _, l := range links {
		if slices.ContainsFunc(s.Charts, func(c *chart) bool { return c.ID == l.Path }) {
			found = append(found, link{Path: s.Path + "#" + l.Path, Text: l.Text})
		}
	}
	return found
}

func menuEvents(events []*eventPage) []link {
	var links []link
	for _, id := range []string{"333", "clock", "333bf", "pyram"} {
		for _, p := range events {
			if p.event.ID == id {
				links = append(links, link{Path: p.Path, Text: shortEvent(p.event)})
			}
		}
	}
	return links
}

func menuCountryProfiles(countries []*countryPage) []link {
	var links []link
	for _, slug := range []string{"united-states", "india", "poland", "brazil"} {
		for _, p := range countries {
			if p.Path == "/countries/"+slug {
				links = append(links, link{Path: p.Path, Text: p.Heading})
			}
		}
	}
	return links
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
