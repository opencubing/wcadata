package analysis

import (
	"cmp"
	"slices"
	"sort"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func MoreLevelPages(data *snapshot.Snapshot, sections []*Section, events []*EventPage) ([]*Section, error) {
	var pages []*Section
	var tabs []Link
	for _, event := range events {
		i := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == event.Event.ID })
		path := LevelPath + "/" + event.Event.ID
		if event.Event.ID == "333" {
			if !slices.ContainsFunc(sections, func(s *Section) bool { return s.Path == ComparePath }) {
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
			intro := func(l locale.Locale) (string, string) {
				name := l.Text(ShortEvent(event.Event))
				return l.Text("How good is your %s result?", name),
					l.Text("Compare your %s result with the distribution of competitors' best official WCA results.", name)
			}
			heading, description := intro(locale.Locale{Tag: "en"})
			pages = append(pages, &Section{Path: path, Name: CompareName, Icon: event.Event.ID,
				Heading: heading, Intro: description, Charts: []*chart.Chart{c}, Introduction: intro})
		}
		tabs = append(tabs, Link{Path: path, Text: cmp.Or(ShortNames[event.Event.ID], ShortEvent(event.Event)), Title: event.Event.Name})
		for _, c := range event.Cards {
			if c.Title == "Level" {
				c.More = &chart.Link{Path: path, Text: "Compare a result"}
			}
		}
	}
	for _, p := range slices.Concat(sections, pages) {
		if p.Name != CompareName {
			continue
		}
		p.Pills = slices.Clone(tabs)
		for i := range p.Pills {
			p.Pills[i].Current = p.Pills[i].Path == p.Path
		}
	}
	return pages, nil
}

func eventLevel(data *snapshot.Snapshot, event int) (*chart.Chart, error) {
	kind, err := UsualKind(data, event)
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
		values[i] = s.Value(float64(v))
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
	build := func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, t := range thresholds {
			share := 100 * float64(t.count) / float64(total)
			bars = append(bars, chart.Bar{Name: l.Text(label, l.Decimal(s.Text(t.cutoff))), Value: share, Text: l.Percentage(share, t.count),
				Tip: []string{l.Text("%s people", l.Count(t.count))}, Row: []string{locale.FormatCount(t.count)}})
		}
		note := l.Text("Of the %s competitors with a valid %s, the share whose all-time best is %s each threshold. Results are measured in %s.",
			l.Count(total), l.Text(KindName(kind)), l.Text(direction), l.Text(s.Name))
		c := percentChart("How you compare", note, "orange", bars)
		c.ID, c.Name = "compare", "How you compare"
		c.Head = []string{l.Text("Result"), l.Text("Share"), l.Text("People")}
		chart.HorizontalColumns(c)
		for i, t := range thresholds {
			c.Rows[i][0], c.Rows[i][1] = l.Text(label, s.Text(t.cutoff)), locale.Percent(bars[i].Value, t.count)
		}
		return c
	}
	c := build(locale.Locale{Tag: "en"})
	c.Localized = build
	return c, nil
}
