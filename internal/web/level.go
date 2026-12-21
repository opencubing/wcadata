package web

import (
	"cmp"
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
			if !slices.ContainsFunc(sections, func(s *section) bool { return s.Path == comparePath }) {
				continue
			}
		} else {
			c, err := eventLevel(data, i)
			if err != nil {
				return nil, err
			}
			if c == nil {
				continue
			}
			intro := func(l locale) (string, string) {
				name := l.text(shortEvent(event.event))
				return l.text("How good is your %s result?", name),
					l.text("Compare your %s result with the distribution of competitors' best official WCA results.", name)
			}
			heading, description := intro(locale{Tag: "en"})
			pages = append(pages, &section{Path: path, Name: compareName, Icon: event.event.ID,
				Heading: heading, Intro: description, Charts: []*chart{c}, introduction: intro})
		}
		tabs = append(tabs, link{Path: path, Text: cmp.Or(shortNames[event.event.ID], shortEvent(event.event)), Title: event.event.Name})
		for _, c := range event.Cards {
			if c.Title == "Level" {
				c.More = &link{Path: path, Text: "Compare a result"}
			}
		}
	}
	for _, p := range slices.Concat(sections, pages) {
		if p.Name != compareName {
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
	direction, label := "at or below", "At most %s"
	if higher {
		direction, label = "at or above", "At least %s"
	}
	type threshold struct {
		cutoff float64
		count  int
	}
	var thresholds []threshold
	total := len(values)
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
		thresholds = append(thresholds, threshold{cutoff, n})
	}
	build := func(l locale) *chart {
		var bars []bar
		for _, t := range thresholds {
			share := 100 * float64(t.count) / float64(total)
			bars = append(bars, bar{Name: l.text(label, l.decimal(s.text(t.cutoff))), Value: share, Text: l.percentage(share, t.count),
				Tip: []string{l.text("%s people", l.count(t.count))}, Row: []string{formatCount(t.count)}})
		}
		note := l.text("Of the %s competitors with a valid %s, the share whose all-time best is %s each threshold. Results are measured in %s.",
			l.count(total), l.text(kindName(kind)), l.text(direction), l.text(s.name))
		c := percentChart("How you compare", note, "orange", bars)
		c.ID, c.Name = "compare", "How you compare"
		c.Head = []string{l.text("Result"), l.text("Share"), l.text("People")}
		horizontalColumns(c)
		for i, t := range thresholds {
			c.Rows[i][0], c.Rows[i][1] = l.text(label, s.text(t.cutoff)), percent(bars[i].Value, t.count)
		}
		return c
	}
	c := build(locale{Tag: "en"})
	c.localized = build
	return c, nil
}
