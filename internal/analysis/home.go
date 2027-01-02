package analysis

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// The only earlier competition is the 1982 world championship.
const firstChartYear = 2003

const countriesPreamble = "Hosting large competitions and producing fast solvers are different measures of a cubing scene. Compare the size and international reach of competitions with where fast 3x3 results are concentrated."

var FeaturedEvents = []string{"333", "222", "444", "pyram", "333oh"}

var landingYears = []int{2026, 2025, 2024}

var landingTopics = []homeTopic{
	{ID: "barriers", Title: "This fast", Preamble: "A sub-10 average is a familiar milestone, but how rare is it in competition? Put time barriers in context, compare the gap to the fastest competitors across events, and see when a single tells a different story from an average."},
	{ID: "record", Title: "World record", Preamble: "Some records fall more than once in a season; others stand for years. See which events produced the most world-record results, which marks lasted longest before falling, and where the biggest improvements came."},
	{ID: "countries", Title: "Countries", Preamble: countriesPreamble},
	{ID: "practice", Title: "Practice", Preamble: "Official results do not tell us how many hours people practice. They do show who returns after debuting, how times change with competition experience, and whether repeat competitors branch out into more events."},
	{ID: "finals", Title: "Finals", Preamble: "A first-round lead is no guarantee of a win. See how often that lead holds, how much the same competitor's average can change from opening round to final, and where valid singles are less common."},
}

type Home struct {
	Year       int
	Summary    string
	Highlights []Highlight
	Tabs       []Link
	Cards      []*chart.Chart
	Analysis   []homeTopic
	Describe   func(locale.Locale) string
}

type Highlight struct{ Path, Title, Text string }

type homeTopic struct {
	ID, Title, Preamble string
	Charts              []*chart.Chart
}

func BuildHomes(data *snapshot.Snapshot, byCompetition []uint32, highlights []Highlight) (map[string]*Home, error) {
	held := make([]bool, len(data.CompetitionDate))
	for _, c := range data.ResultCompetition {
		held[c] = true
	}
	competitions := 0
	for _, h := range held {
		if h {
			competitions++
		}
	}
	summary := func(l locale.Locale) string {
		return l.Text("Charts and analysis of speedcubing, from %s official results of %s people in %s competitions.",
			l.Count(len(data.ResultPerson)), l.Count(len(data.PersonID)), l.Count(competitions))
	}

	years := []int{0}
	tabs := []Link{{Path: "/", Text: "All years"}}
	for _, year := range landingYears {
		if year >= data.FirstYear && year <= data.LastYear {
			years = append(years, year)
			tabs = append(tabs, Link{Path: "/years/" + strconv.Itoa(year), Text: strconv.Itoa(year)})
		}
	}
	homes := make(map[string]*Home, len(years))
	for i, year := range years {
		h := &Home{Year: year, Describe: summary, Highlights: highlights, Tabs: slices.Clone(tabs), Analysis: slices.Clone(landingTopics)}
		h.Tabs[i].Current = true
		if err := h.buildCharts(data, byCompetition, year); err != nil {
			return nil, fmt.Errorf("landing %s: %w", tabs[i].Text, err)
		}
		h.Summary = h.Describe(locale.Locale{Tag: "en"})
		homes[tabs[i].Path] = h
	}
	return homes, nil
}

func (h *Home) buildCharts(data *snapshot.Snapshot, byCompetition []uint32, year int) error {
	a := landingAttendance(data, byCompetition, year)
	if year != 0 {
		people, meets := 0, 0
		for _, visits := range a.visits {
			if visits > 0 {
				people++
			}
		}
		for _, n := range a.meets {
			meets += n
		}
		competition := "competitions"
		if meets == 1 {
			competition = "competition"
		}
		h.Describe = func(l locale.Locale) string {
			return l.Text("Official WCA results for %d: %s competitors across %s %s. Explore participation, times and records for the year.",
				year, l.Count(people), l.Count(meets), l.Text(competition)) + periodNote(l, data, year)
		}
	}
	h.Cards = a.hero()
	speed, err := landingSpeed(data, year)
	if err != nil {
		return err
	}
	countries, err := landingCountries(data, year, a)
	if err != nil {
		return err
	}
	charts := [][]*chart.Chart{speed, nil, countries, nil, nil}
	if year != 0 {
		charts[1], charts[3], charts[4] = landingRecords(data, year), landingPractice(data, year, a), landingFinals(data, year)
	}
	for i, topic := range charts {
		if year == 0 {
			topic = slices.DeleteFunc(topic, func(c *chart.Chart) bool { return c.More == nil })
		}
		for _, c := range topic {
			c.Subheading = true
			if year != 0 {
				period := func(l locale.Locale) string {
					if note := periodNote(l, data, year); note != "" {
						return note
					}
					return " " + l.Text("Selected year: %d.", year)
				}
				c.Note += period(locale.Locale{Tag: "en"})
				build := c.Localized
				c.Localized = func(l locale.Locale) *chart.Chart {
					local := build(l)
					local.Note += period(l)
					return local
				}
			}
		}
		h.Analysis[i].Charts = topic
	}
	if year == 0 {
		h.Analysis[0].Preamble = "A sub-10 average is a familiar milestone, but how rare is it in competition?"
	}
	if year != 0 {
		h.dropEmptyTopics()
	}
	return nil
}

func (h *Home) dropEmptyTopics() {
	h.Analysis = slices.DeleteFunc(h.Analysis, func(topic homeTopic) bool { return len(topic.Charts) == 0 })
}

func LocalizeHome(l locale.Locale, h *Home, paths map[string]string, files map[string][]byte) (*Home, error) {
	local := *h
	local.Summary = h.Describe(l)
	cards, err := LocalizeCharts(l, h.Cards, paths, files)
	if err != nil {
		return nil, err
	}
	local.Cards = cards
	local.Analysis = slices.Clone(h.Analysis)
	for i := range local.Analysis {
		topic := &local.Analysis[i]
		topic.Charts, err = LocalizeCharts(l, topic.Charts, paths, files)
		if err != nil {
			return nil, err
		}
	}
	return &local, nil
}

func (h *Home) AddSectionCharts(sections []*Section) {
	for _, feature := range []struct {
		topic, section, preamble string
		ids                      []string
	}{
		{"record", "events", "Some records fall more than once in a season; others stand for years.", []string{"record-activity"}},
		{"finals", "events", "A first-round lead is no guarantee of a win.", []string{"finals-leaders"}},
		{"countries", "countries", "Hosting large competitions and producing fast solvers are different measures of a cubing scene.", []string{"top-history", "fastest"}},
		{"people", "people", "Showing up and breaking records are two ways to leave a mark on speedcubing. See who has competed most often and who has set the most world records.", []string{"competitions", "records"}},
		{"trends", "trends", "Growth is not just about bringing in more newcomers. Look at how long competitors stay active and how many countries are represented each year.", []string{"staying", "reach"}},
		{"events", "events", "Popularity tells only part of the story. Compare how many people compete in each event, how far typical results sit from the fastest, and how often rounds end without a valid result.", []string{"popular", "distance", "failed"}},
	} {
		i := slices.IndexFunc(sections, func(s *Section) bool { return s.Path == "/"+feature.section })
		if i < 0 {
			continue
		}
		s := sections[i]
		var charts []*chart.Chart
		for _, id := range feature.ids {
			j := slices.IndexFunc(s.Charts, func(c *chart.Chart) bool { return c.ID == id })
			if j < 0 {
				continue
			}
			c := *s.Charts[j]
			c.ID, c.Subheading = feature.section+"-"+id, true
			c.Bands = slices.Clone(c.Bands)
			c.More = &chart.Link{Path: s.Path + "#" + id, Text: "See on the " + s.Name + " page"}
			charts = append(charts, &c)
		}
		if len(charts) == 0 {
			continue
		}
		j := slices.IndexFunc(h.Analysis, func(topic homeTopic) bool { return topic.ID == feature.topic })
		if j < 0 {
			h.Analysis = append(h.Analysis, homeTopic{ID: feature.topic, Title: s.Name, Preamble: feature.preamble, Charts: charts})
		} else {
			h.Analysis[j].Preamble = feature.preamble
			h.Analysis[j].Charts = append(h.Analysis[j].Charts, charts...)
		}
	}
	h.dropEmptyTopics()
}

func chartYears(data *snapshot.Snapshot) (first int, names []string) {
	first = max(firstChartYear, data.FirstYear)
	return first, yearNames(first, data.LastYear-first+1)
}

func yearNames(first, count int) []string {
	var names []string
	for i := range count {
		names = append(names, strconv.Itoa(first+i))
	}
	return names
}
