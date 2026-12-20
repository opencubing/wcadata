package web

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// The only earlier competition is the 1982 world championship.
const firstChartYear = 2003

// The first one is that of the front page.
var tabEvents = []string{"333", "222", "pyram", "444", "333oh"}

type home struct {
	Summary    string
	Highlights []highlight
	Tabs       []link
	Cards      []*chart
	Analysis   []*chart
	More       *link
}

type highlight struct{ Path, Title, Text string }

func buildHomes(data *snapshot.Snapshot, events []*eventPage, highlights []highlight, countries []*fastest) (map[string]*home, error) {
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

	homes := map[string]*home{"/": {Summary: summary, Highlights: highlights}}
	var tabs []link
	for _, id := range tabEvents {
		i := slices.IndexFunc(events, func(p *eventPage) bool { return p.event.ID == id })
		if i < 0 {
			continue
		}
		path := "/" + id
		if len(tabs) == 0 {
			path = "/"
		}
		event := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == id })
		if event < 0 {
			continue
		}
		name := shortEvent(events[i].event)
		analysis, err := buildHomeAnalysis(data, event, countries)
		if err != nil {
			return nil, err
		}
		tabs = append(tabs, link{Path: path, Text: strings.TrimPrefix(name, "3x3x3 "), Icon: id})
		homes[path] = &home{Summary: summary, Highlights: highlights, Cards: events[i].Cards, Analysis: analysis, More: &link{Path: events[i].Path, Text: "More about " + name}}
	}
	for path, h := range homes {
		for _, t := range tabs {
			t.Current = t.Path == path
			h.Tabs = append(h.Tabs, t)
		}
	}
	return homes, nil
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
