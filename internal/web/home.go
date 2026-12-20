package web

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// The only earlier competition is the 1982 world championship.
const firstChartYear = 2003

var featuredEvents = []string{"333", "222", "444", "pyram", "333oh"}
var landingYears = []int{2026, 2025, 2024}
var landingTopics = []struct{ id, title string }{
	{"barriers", "This fast"},
	{"record", "World record"},
	{"countries", "Countries"},
	{"practice", "Practice"},
	{"finals", "Finals"},
}

type home struct {
	Summary    string
	Highlights []highlight
	Tabs       []link
	Cards      []*chart
	Analysis   []homeTopic
}

type highlight struct{ Path, Title, Text string }

type homeTopic struct {
	ID, Title string
	Charts    []*chart
}

func buildHomes(data *snapshot.Snapshot, byCompetition []uint32, highlights []highlight) (map[string]*home, error) {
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
	summary := fmt.Sprintf("Charts and analysis of speedcubing, from %s official results of %s people in %s competitions.",
		formatCount(len(data.ResultPerson)), formatCount(len(data.PersonID)), formatCount(competitions))

	years := []int{0}
	tabs := []link{{Path: "/", Text: "All years"}}
	for _, year := range landingYears {
		if year >= data.FirstYear && year <= data.LastYear {
			years = append(years, year)
			tabs = append(tabs, link{Path: "/years/" + strconv.Itoa(year), Text: strconv.Itoa(year)})
		}
	}
	homes := make(map[string]*home, len(years))
	for i, year := range years {
		h := &home{Summary: summary, Highlights: highlights, Tabs: slices.Clone(tabs)}
		h.Tabs[i].Current = true
		for _, topic := range landingTopics {
			h.Analysis = append(h.Analysis, homeTopic{ID: topic.id, Title: topic.title})
		}
		if err := h.buildCharts(data, byCompetition, year); err != nil {
			return nil, fmt.Errorf("landing %s: %w", tabs[i].Text, err)
		}
		homes[tabs[i].Path] = h
	}
	return homes, nil
}

func (h *home) buildCharts(data *snapshot.Snapshot, byCompetition []uint32, year int) error {
	a := landingAttendance(data, byCompetition, year)
	h.Cards = a.hero()
	speed, err := landingSpeed(data, year)
	if err != nil {
		return err
	}
	countries, err := landingCountries(data, year, a)
	if err != nil {
		return err
	}
	charts := [][]*chart{speed, landingRecords(data, year), countries, landingPractice(data, year, a), landingFinals(data, year)}
	for i, topic := range charts {
		for _, c := range topic {
			c.Subheading = true
			if note := periodNote(data, year); note != "" {
				c.Note += note
			} else if year != 0 {
				c.Note += fmt.Sprintf(" Selected year: %d.", year)
			}
		}
		h.Analysis[i].Charts = topic
	}
	h.Analysis = slices.DeleteFunc(h.Analysis, func(topic homeTopic) bool { return len(topic.Charts) == 0 })
	return nil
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
