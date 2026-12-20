package web

import (
	"cmp"
	"fmt"
	"slices"
	"sort"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func moreLevelPages(data *snapshot.Snapshot, sections []*section, events []*eventPage) ([]*section, error) {
	var pages []*section
	var tabs []link
	for _, event := range events {
		i := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == event.event.ID })
		path := levelPath + "/" + event.event.ID
		if event.event.ID == "333" {
			if !slices.ContainsFunc(sections, func(s *section) bool { return s.Path == levelPath }) {
				continue
			}
			path = levelPath
		} else {
			c, err := eventLevel(data, i)
			if err != nil {
				return nil, err
			}
			if c == nil {
				continue
			}
			pages = append(pages, &section{Path: path, Name: "Find your level", Icon: event.event.ID,
				Heading: "How good is your " + shortEvent(event.event) + " result?",
				Intro:   "Use official competition results to see where your result sits in the distribution.", Charts: []*chart{c}})
		}
		tabs = append(tabs, link{Path: path, Text: cmp.Or(shortNames[event.event.ID], shortEvent(event.event)), Title: event.event.Name})
		for _, c := range event.Cards {
			if c.Title == "Level" {
				c.More = &link{Path: path, Text: "Find your level"}
			}
		}
	}
	for _, p := range slices.Concat(sections, pages) {
		if p.Path != levelPath && p.Name != "Find your level" {
			continue
		}
		p.Pills = slices.Clone(tabs)
		for i := range p.Pills {
			p.Pills[i].Current = p.Pills[i].Path == p.Path
		}
	}
	return pages, nil
}

func eventLevel(data *snapshot.Snapshot, event int) (*chart, error) {
	kind, err := usualKind(data, event)
	if err != nil {
		return nil, err
	}
	ranking, err := data.Ranking(event, kind, 0)
	if err != nil {
		return nil, err
	}
	results := worldResults(data, ranking, kind)
	if len(results) == 0 {
		return nil, nil
	}
	e := data.Events[event]
	s := scaleOf(e, kind, float64(results[len(results)-1]))
	values := make([]float64, len(results))
	for i, v := range results {
		values[i] = s.value(float64(v))
	}
	higher := e.Format == "multi"
	direction, label := "at or below", "At most "
	if higher {
		direction, label = "at or above", "At least "
	}
	var bars []bar
	previous := -1.0
	for _, p := range []int{10, 25, 50, 75, 90} {
		cutoff := values[(len(values)-1)*p/100]
		if e.Format == "time" {
			cutoff = max(.01, float64(roundTime(cutoff*100))/100)
		}
		if previous == cutoff {
			continue
		}
		previous = cutoff
		n := sort.Search(len(values), func(i int) bool {
			if higher {
				return values[i] < cutoff
			}
			return values[i] > cutoff
		})
		share := 100 * float64(n) / float64(len(values))
		bars = append(bars, bar{Name: label + s.text(cutoff), Value: share, Text: percent(share, n),
			Tip: []string{formatCount(n) + " people"}, Row: []string{formatCount(n)}})
	}
	note := fmt.Sprintf("Of the %s competitors with a valid %s, the share whose all-time best is %s each threshold. Results are measured in %s.", formatCount(len(values)), kindName(kind), direction, s.name)
	c := percentChart("How you compare", note, "orange", bars)
	c.ID, c.Name, c.Head = "compare", "How you compare", []string{"Result", "Share", "People"}
	horizontalColumns(c)
	return c, nil
}
