package web

import (
	"slices"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
)

type menuItem struct {
	Path, Text string
	Groups     []analysis.Group
	Links      []analysis.Link
	Quick      []analysis.Link
	Profiles   analysis.Group
}

func buildMenu(sections []*analysis.Section, events []*analysis.EventPage, countries []*analysis.CountryPage, continents []*analysis.ContinentPage) (menu []menuItem, level *analysis.Link) {
	level = &analysis.Link{Path: analysis.LevelPath, Text: analysis.ProfileName}
	for _, s := range sections {
		if s.Name == analysis.CompareName || s.Path == analysis.ContinentsPath {
			continue
		}
		item := menuItem{Path: s.Path, Text: s.Name}
		switch s.Path {
		case "/events":
			item.Quick = menuCharts(s, analysis.Link{Path: "popular", Text: "Participation by event"})
			item.Groups = []analysis.Group{
				{ID: "", Name: "Across events", Links: menuCharts(s,
					analysis.Link{Path: "debut-events", Text: "Events at a first competition"}, analysis.Link{Path: "first-entry", Text: "First time in an event"}, analysis.Link{Path: "together", Text: "Which events go together?"},
					analysis.Link{Path: "growing", Text: "Growing events"}, analysis.Link{Path: "failed", Text: "Result reliability"},
					analysis.Link{Path: "level-map", Text: "Your level in other events"}, analysis.Link{Path: "faster", Text: "Which events got faster?"}, analysis.Link{Path: "distance", Text: "Distance from the world best"},
					analysis.Link{Path: "top-age", Text: "Age of the top 100"}, analysis.Link{Path: "gap", Text: "Singles vs averages"}), More: nil},
				{ID: "", Name: "Records and finals", Links: menuCharts(s,
					analysis.Link{Path: "record-activity", Text: "Records by event"}, analysis.Link{Path: "record-drought", Text: "Longest-standing records"},
					analysis.Link{Path: "record-improvement", Text: "Biggest record gains"}, analysis.Link{Path: "closest-finals", Text: "Closest finals"}, analysis.Link{Path: "finals-leaders", Text: "First-round leaders"},
					analysis.Link{Path: "finals-dnf", Text: "DNFs in finals"}), More: nil},
				{ID: "", Name: "Event profiles", Links: menuEvents(events), More: nil},
				{ID: "", Name: "Attempt volume", Links: menuCharts(s, analysis.Link{Path: "solves-by-country", Text: "Attempts by country"}, analysis.Link{Path: "solves-by-continent", Text: "Attempts by continent"}, analysis.Link{Path: "solves-by-person", Text: "Attempts by competitor"}), More: nil},
			}
		case "/countries":
			item.Quick = menuCharts(s, analysis.Link{Path: "fastest", Text: "Fastest countries"})
			item.Groups = []analysis.Group{
				{ID: "", Name: "Competitive depth", Links: menuCharts(s, analysis.Link{Path: "size", Text: "Participation and speed"}, analysis.Link{Path: "top", Text: "World top 100 by country"}, analysis.Link{Path: "top-history", Text: "World top 100 over time"}, analysis.Link{Path: "elite-share", Text: "3x3 elite by continent"}, analysis.Link{Path: "winning", Text: "Winning average by country"}), More: nil},
				{ID: "", Name: "Continents", Links: menuContinents(sections, continents), More: nil},
				{ID: "", Name: "Local participation", Links: menuCharts(s, analysis.Link{Path: "visitors", Text: "International competitions"}, analysis.Link{Path: "calendar-balance", Text: "Calendar balance"}, analysis.Link{Path: "growing", Text: "Growing scenes"}, analysis.Link{Path: "staying", Text: "Who keeps competing?"}, analysis.Link{Path: "abroad", Text: "Competing abroad"}, analysis.Link{Path: "standout-events", Text: "Standout events"}), More: nil},
			}
			item.Profiles = menuCountries(countries)
		case "/people":
			item.Quick = []analysis.Link{*level}
			item.Groups = []analysis.Group{
				{ID: "", Name: "Getting started", Links: menuCharts(s, analysis.Link{Path: "return-timing", Text: "When newcomers come back"}, analysis.Link{Path: "debut-return", Text: "Return after debut"}, analysis.Link{Path: "times", Text: "Competitions per person"}), More: nil},
				{ID: "", Name: "Performance", Links: menuCharts(s, analysis.Link{Path: "practice", Text: "Results across visits"}, analysis.Link{Path: "personal-bests", Text: "Personal bests by experience"}, analysis.Link{Path: "debut-level", Text: "Progress in two years"}, analysis.Link{Path: "breaking", Text: "Breaking 20, 15 and 10 seconds"}, analysis.Link{Path: "comebacks", Text: "Back after two years"}, analysis.Link{Path: "best-timing", Text: "When the best comes"}, analysis.Link{Path: "reaching-final", Text: "Getting into the final"}, analysis.Link{Path: "finals", Text: "First rounds and finals"}, analysis.Link{Path: "events", Text: "Events per person"}), More: nil},
				{ID: "", Name: "Career totals", Links: menuCharts(s, analysis.Link{Path: "podiums", Text: "Reaching a podium"}, analysis.Link{Path: "competitions", Text: "Most competitions attended"}, analysis.Link{Path: "records", Text: "World records"}, analysis.Link{Path: "dnfs", Text: "DNF volume"}), More: nil},
			}
		case "/trends":
			item.Quick = menuCharts(s, analysis.Link{Path: "held", Text: "Competitions held"})
			item.Groups = []analysis.Group{
				{ID: "", Name: "Participation", Links: menuCharts(s, analysis.Link{Path: "competitors", Text: "New and returning competitors"}, analysis.Link{Path: "experience", Text: "Experience of the field"}, analysis.Link{Path: "first-timers", Text: "First-timers per competition"}, analysis.Link{Path: "visits-per-person", Text: "Visits per competitor"}, analysis.Link{Path: "staying", Text: "Long-term retention"}), More: nil},
				{ID: "", Name: "Competition calendar", Links: menuCharts(s, analysis.Link{Path: "months", Text: "Competitions by month"}, analysis.Link{Path: "seasonality", Text: "Seasons by continent"}, analysis.Link{Path: "size", Text: "Competition size"}, analysis.Link{Path: "events-held", Text: "Events per competition"}), More: nil},
				{ID: "", Name: "Global reach", Links: menuCharts(s, analysis.Link{Path: "reach", Text: "Countries represented"}, analysis.Link{Path: "gender", Text: "Women in competition"}), More: nil},
			}
		}
		item.Groups = slices.DeleteFunc(item.Groups, func(g analysis.Group) bool { return len(g.Links) == 0 })
		menu = append(menu, item)
	}
	return append(menu, menuItem{Path: analysis.AboutPath, Text: "About",
		Links: []analysis.Link{
			{Path: analysis.AboutPath, Text: "About WCA Analysis"},
			{Path: analysis.AboutPath + "#methodology", Text: "Methodology"},
			{Path: "/data-sources", Text: "Data sources"},
		},
		Quick: []analysis.Link{{Path: "/data-sources", Text: "Data sources"}},
		Groups: []analysis.Group{
			{ID: "", Name: "Project and data", Links: []analysis.Link{
				{Path: analysis.AboutPath + "#methodology", Text: "Methodology"},
				{Path: analysis.AboutPath + "#data", Text: "How we use the WCA export"},
			}, More: nil},
			{ID: "", Name: "Site policies", Links: []analysis.Link{
				{Path: "/terms-of-use", Text: "Terms of use"},
				{Path: "/privacy-policy", Text: "Privacy policy"},
			}, More: nil},
		},
	}), level
}

func menuCharts(s *analysis.Section, links ...analysis.Link) []analysis.Link {
	var found []analysis.Link
	for _, l := range links {
		if slices.ContainsFunc(s.Charts, func(c *chart.Chart) bool { return c.ID == l.Path }) {
			found = append(found, analysis.Link{Path: s.Path + "#" + l.Path, Text: l.Text})
		}
	}
	return found
}

func menuContinents(sections []*analysis.Section, pages []*analysis.ContinentPage) []analysis.Link {
	var links []analysis.Link
	for _, p := range pages {
		links = append(links, analysis.Link{Path: p.Path, Text: p.Heading})
	}
	i := slices.IndexFunc(sections, func(s *analysis.Section) bool { return s.Path == analysis.ContinentsPath })
	if i < 0 {
		return links
	}
	links = append(links, analysis.Link{Path: analysis.ContinentsPath, Text: "Compare the continents"})
	for _, c := range sections[i].Charts {
		links = append(links, analysis.Link{Path: analysis.ContinentsPath + "#" + c.ID, Text: c.Name})
	}
	return links
}

func menuEvents(events []*analysis.EventPage) []analysis.Link {
	links := make([]analysis.Link, 0, len(events))
	for _, p := range events {
		links = append(links, analysis.Link{Path: p.Path, Text: analysis.ShortEvent(p.Event)})
	}
	return links
}

func menuCountries(countries []*analysis.CountryPage) analysis.Group {
	profiles := analysis.Group{Name: "Country profiles"}
	for _, slug := range []string{
		"china", "united-states", "poland", "australia", "canada",
		"philippines", "united-kingdom", "india", "mexico", "brazil",
	} {
		for _, p := range countries {
			if p.Path == "/countries/"+slug {
				profiles.Links = append(profiles.Links, analysis.Link{Path: p.Path, Text: p.Heading, Icon: p.Icon})
			}
		}
	}
	return profiles
}

func buildFooter(menu []menuItem, events []*analysis.EventPage) []analysis.Group {
	explore, main, about := analysis.Group{Name: "Explore"}, analysis.Group{Name: "Main events"}, analysis.Group{Name: "About"}
	for _, item := range menu {
		if item.Path == analysis.AboutPath {
			about.Links = item.Links
			continue
		}
		explore.Links = append(explore.Links, analysis.Link{Path: item.Path, Text: item.Text})
	}
	for _, id := range analysis.FeaturedEvents {
		for _, p := range events {
			if p.Event.ID == id {
				main.Links = append(main.Links, analysis.Link{Path: p.Path, Text: analysis.ShortEvent(p.Event)})
			}
		}
	}
	return slices.DeleteFunc([]analysis.Group{explore, main, about}, func(g analysis.Group) bool { return len(g.Links) == 0 })
}
