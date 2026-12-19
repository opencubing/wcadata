package web

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// firstChartYear is the first year with regular competitions. The only earlier
// one is the 1982 world championship.
const firstChartYear = 2003

// tabEvents are the events with the most people. The first one is that of the
// front page.
var tabEvents = []string{"333", "222", "pyram", "444", "333oh"}

// home is what the front page shows, for one of the events in its tabs.
type home struct {
	Summary    string
	Highlights []highlight
	Tabs       []link
	Cards      []*chart
	More       *link // the page of the event
}

// highlight is a page that the front page recommends.
type highlight struct{ Path, Title, Text string }

// buildHomes returns the front page and its variants by address. They share the
// charts with the pages of the events.
func buildHomes(data *snapshot.Snapshot, events []*eventPage, highlights []highlight) map[string]*home {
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
		name := shortEvent(events[i].event)
		tabs = append(tabs, link{Path: path, Text: strings.TrimPrefix(name, "3x3x3 ")})
		homes[path] = &home{Summary: summary, Highlights: highlights, Cards: events[i].Cards, More: &link{Path: events[i].Path, Text: "More about " + name}}
	}
	for path, h := range homes {
		for _, t := range tabs {
			t.Current = t.Path == path
			h.Tabs = append(h.Tabs, t)
		}
	}
	return homes
}

// chartYears returns the first year that charts show, and the names of all.
func chartYears(data *snapshot.Snapshot) (first int, names []string) {
	first = max(firstChartYear, data.FirstYear)
	for y := first; y <= data.LastYear; y++ {
		names = append(names, strconv.Itoa(y))
	}
	return first, names
}
