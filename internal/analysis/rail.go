package analysis

import (
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
)

type chartGroup struct {
	Title  string
	Charts []*chart.Chart
}

type chartCategory struct {
	title string
	ids   []string
}

func (s *Section) ChartGroups() []chartGroup {
	var categories []chartCategory
	switch {
	case s.Path == "/events":
		categories = []chartCategory{
			{"Participation", []string{"popular", "debut-events", "first-entry", "growing", "together"}},
			{"Competition volume", []string{"solves-by-country", "solves-by-continent", "solves-by-person"}},
			{"Speed and progression", []string{"level-map", "faster", "top-age", "distance", "gap"}},
			{"World records", []string{"record-activity", "record-drought", "record-improvement"}},
			{"Finals", []string{"closest-finals", "finals-leaders", "finals-dnf"}},
			{"Reliability", []string{"failed"}},
		}
	case s.Path == "/countries":
		categories = []chartCategory{
			{"Competitive depth", []string{"fastest", "size", "top", "top-history", "elite-share", "winning"}},
			{"Participation and access", []string{"visitors", "calendar-balance", "growing", "staying", "abroad", "standout-events"}},
		}
	case s.Path == "/people":
		categories = []chartCategory{
			{"Getting started", []string{"return-timing", "debut-return", "times", "events"}},
			{"Performance", []string{"practice", "personal-bests", "debut-level", "breaking", "comebacks", "best-timing", "reaching-final", "finals"}},
			{"Career milestones", []string{"podiums", "competitions", "records"}},
			{"Attempt outcomes", []string{"dnfs"}},
		}
	case s.Path == "/trends":
		categories = []chartCategory{
			{"Participation over time", []string{"competitors", "experience", "first-timers", "visits-per-person", "staying", "gender"}},
			{"Competitions", []string{"held", "size", "events-held", "months", "seasonality"}},
			{"Global reach", []string{"reach"}},
		}
	case strings.HasPrefix(s.Path, "/events/"):
		categories = []chartCategory{
			{"Speed and records", []string{"barriers", timeDistributionID, "record"}},
			{"Competition volume", []string{"solves-by-country", "solves-by-person"}},
			{"Geography", []string{"top", "countries"}},
			{"Competition performance", []string{"winning", "practice", "personal-bests", "finals"}},
		}
	case s.Path == ContinentsPath:
		categories = []chartCategory{
			{"Participation", []string{"competitors", "growing", "staying", "events"}},
			{"Competitions", []string{"held"}},
			{"Speed and progression", []string{"speed", "level"}},
		}
	case strings.HasPrefix(s.Path, "/countries/"):
		categories = []chartCategory{
			{"Competitive depth", []string{"fastest-people", "fastest-countries"}},
			{"Participation", []string{"competitors"}},
			{"Event strengths", []string{"strongest-events", "best-results", "events"}},
			{"Local scene", []string{"held", "newcomers", "retention", "regulars"}},
		}
	}
	remainder := "Analysis"
	if strings.HasPrefix(s.Path, LevelPath) {
		remainder = "Result distribution"
	}
	return groupCharts(s.Charts, remainder, categories...)
}

func (p *Fastest) ChartGroups() []chartGroup {
	return groupCharts(Present(p.Chart, p.Scatter), "Country comparison")
}

func groupCharts(charts []*chart.Chart, remainder string, categories ...chartCategory) []chartGroup {
	var groups []chartGroup
	used := make(map[string]bool, len(charts))
	for _, category := range categories {
		g := chartGroup{Title: category.title}
		for _, id := range category.ids {
			if i := slices.IndexFunc(charts, func(c *chart.Chart) bool { return c.ID == id }); i >= 0 {
				g.Charts = append(g.Charts, charts[i])
				used[id] = true
			}
		}
		if len(g.Charts) > 0 {
			groups = append(groups, g)
		}
	}
	g := chartGroup{Title: remainder}
	for _, c := range charts {
		if !used[c.ID] {
			g.Charts = append(g.Charts, c)
		}
	}
	if len(g.Charts) > 0 {
		groups = append(groups, g)
	}
	return groups
}
