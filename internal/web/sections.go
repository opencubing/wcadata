package web

import (
	"cmp"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// section is a page with one chart that the menu leads to.
type section struct {
	Path, Name     string // Name is the text of the menu
	Heading, Intro string
	Chart          *chart
}

// buildSections returns the sections that have something to show.
func buildSections(data *snapshot.Snapshot) ([]*section, error) {
	events, err := popularEvents(data)
	if err != nil {
		return nil, err
	}
	all := []*section{
		{"/events", "Events", "Which events do people choose?",
			"Almost everyone solves the 3x3x3. This shows how many go on to the other events.", events},
	}
	return slices.DeleteFunc(all, func(s *section) bool { return s.Chart == nil }), nil
}

// popularEvents counts the people with a valid result in each event.
func popularEvents(data *snapshot.Snapshot) (*chart, error) {
	type eventPeople struct {
		name   string
		people int
	}
	var events []eventPeople
	for i, e := range data.Events {
		ranking, err := data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return nil, err
		}
		if _, people := data.Page(ranking, snapshot.Single, snapshot.Region{}, 0, 0); people > 0 {
			events = append(events, eventPeople{e.Name, people})
		}
	}
	if len(events) == 0 {
		return nil, nil
	}
	slices.SortStableFunc(events, func(a, b eventPeople) int { return cmp.Compare(b.people, a.people) })
	var bars []bar
	for _, e := range events {
		bars = append(bars, countBar(e.name, e.people, "people"))
	}
	c := countChart("Most popular events", "People with at least one valid result in each event.", "orange", bars)
	c.Head = []string{"Event", "People"}
	return c, nil
}

// countBar is a bar for a number of things.
func countBar(name string, n int, things string) bar {
	return bar{Name: name, Value: float64(n), Text: formatCount(n), Tip: []string{formatCount(n) + " " + things}}
}

// countChart compares numbers of things.
func countChart(title, note, color string, bars []bar) *chart {
	highest := 0.0
	for _, b := range bars {
		highest = max(highest, b.Value)
	}
	c := barChart(title, note, bars, max(1, axisStep(highest)), func(v float64) string { return compact(int(v)) })
	c.Color = color
	return c
}
