package analysis

import (
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Centiseconds, for 3x3x3.
var debutLimits = []int{1000, 1200, 1500, 2000, 2500, 3000, 4000, 6000}

const (
	debutFollowYears = 2
	yearInDate       = 10000 // of a YYYYMMDD date
)

// People who stopped would show how long they stayed, not how far they got.
func debutProgress(data *snapshot.Snapshot, event int) *chart.Chart {
	type career struct {
		debut, best int32
		first       uint32 // competition of the debut
		date        uint32
		stayed      bool
	}
	careers := make([]career, len(data.PersonID))
	from, to := data.EventResults(event)
	// Results are sorted by competition, and competitions by date.
	for r := from; r < to; r++ {
		average := data.ResultAverage[r]
		if average <= 0 {
			continue
		}
		c, competition := &careers[data.ResultPerson[r]], data.ResultCompetition[r]
		date := data.CompetitionDate[competition]
		switch {
		case c.debut == 0:
			*c = career{debut: average, best: average, first: competition, date: date}
		case c.first == competition:
			c.debut, c.best = min(c.debut, average), min(c.best, average)
		case date <= c.date+debutFollowYears*yearInDate:
			c.best = min(c.best, average)
			c.stayed = c.stayed || date > c.date+(debutFollowYears-1)*yearInDate
		}
	}
	type group struct {
		index, people int
		best          []int32
		median        float64
	}
	groups := make([]group, len(debutLimits)+1)
	deadline := yearsAgo(data, debutFollowYears)
	for _, c := range careers {
		if c.debut == 0 || c.date > deadline {
			continue
		}
		i := 0
		for i < len(debutLimits) && int(c.debut) >= debutLimits[i] {
			i++
		}
		groups[i].index = i
		groups[i].people++
		if c.stayed {
			groups[i].best = append(groups[i].best, c.best)
		}
	}
	groups = slices.DeleteFunc(groups, func(g group) bool { return len(g.best) < minSample })
	if len(groups) < 2 {
		return nil
	}
	slowest, largest := 0.0, 0
	for i := range groups {
		g := &groups[i]
		slices.Sort(g.best)
		g.median = middleResult(g.best)
		slowest = max(slowest, g.median)
		if len(g.best) > len(groups[largest].best) {
			largest = i
		}
	}
	s := scaleOf(data.Events[event], snapshot.Average, slowest)
	limit := func(i int) string { return s.Axis(s.Value(float64(debutLimits[i]))) }
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, g := range groups {
			var name string
			switch g.index {
			case 0:
				name = l.Text("Under %s", limit(0)+" s")
			case len(debutLimits):
				name = l.Text("%s or more", limit(g.index-1)+" s")
			default:
				name = l.Text("%s to %s", limit(g.index-1), limit(g.index)+" s")
			}
			value := s.Value(g.median)
			bars = append(bars, chart.Bar{Name: name, Value: value, Text: l.Decimal(s.Text(value)),
				Tip: []string{l.Text("median best average"), l.Text("%s of %s still competing", l.Count(len(g.best)), l.Count(g.people))},
				Row: []string{locale.FormatCount(len(g.best)), locale.FormatCount(g.people)}})
		}
		c := chart.Bars("How far do people get in two years?",
			l.Text("Median best 3x3 average two years after a person's first one, in seconds. People are grouped by their best average at that first competition, and only those with a valid average during the second year count. Many stop before then, so this does not predict what a newcomer will reach. Each group has at least %d people.", minSample),
			bars, s.Step(s.Value(slowest)))
		c.Color = "green"
		c.Head = l.Labels("First average", "Median best average", "Still competing", "Group size")
		g, b := groups[largest], bars[largest]
		c.Observation = l.Text("First average %s: the median best after two years was %s, among the %s of %s people still competing in the second year.",
			b.Name, b.Text, l.Count(len(g.best)), l.Count(g.people))
		for i, g := range groups {
			c.Rows[i][1] = s.Text(s.Value(g.median))
		}
		return c
	})
}
