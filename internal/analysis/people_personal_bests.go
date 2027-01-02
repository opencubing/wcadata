package analysis

import (
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// The last competition of each group. The first one of a career has no earlier result to beat.
var bestGroups = []int{2, 3, 4, 5, 10, 20, 30, 50, 100}

func personalBests(data *snapshot.Snapshot, event int) (*chart.Chart, error) {
	kind, err := UsualKind(data, event)
	if err != nil {
		return nil, err
	}
	results := data.ResultSingle
	if kind == snapshot.Average {
		results = data.ResultAverage
	}
	type career struct {
		best, before int32 // before is the best of the earlier competitions
		last         uint32
		visits       int
		group        int // last group reached, plus one
	}
	careers := make([]career, len(data.PersonID))
	groups := len(bestGroups) + 1
	visits, improved, people := make([]int, groups), make([]int, groups), make([]int, groups)
	finish := func(c *career) {
		if c.visits < 2 {
			return
		}
		g := 0
		for g < len(bestGroups) && c.visits > bestGroups[g] {
			g++
		}
		visits[g]++
		if c.best < c.before {
			improved[g]++
		}
		if c.group != g+1 {
			c.group = g + 1
			people[g]++
		}
	}
	// Results are sorted by competition, and competitions by date.
	from, to := data.EventResults(event)
	for r := from; r < to; r++ {
		value := results[r]
		if value <= 0 {
			continue
		}
		c, competition := &careers[data.ResultPerson[r]], data.ResultCompetition[r]
		if c.visits == 0 || c.last != competition {
			finish(c)
			c.before, c.last = c.best, competition
			c.visits++
		}
		if c.best == 0 || value < c.best {
			c.best = value
		}
	}
	for i := range careers {
		finish(&careers[i])
	}
	shown := 0
	for shown < groups && people[shown] >= minSample {
		shown++
	}
	if shown < 3 {
		return nil, nil
	}
	e := data.Events[event]
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		var shares []string
		for g := range shown {
			share := 100 * float64(improved[g]) / float64(visits[g])
			shares = append(shares, locale.Percent(share, improved[g]))
			bars = append(bars, chart.Bar{
				Name: bestGroupName(g, l), Value: share, Text: l.Percentage(share, improved[g]),
				Tip: []string{l.Text("set a new best"), l.Text("%s of %s competitions", l.Count(improved[g]), l.Count(visits[g]))},
				Row: []string{locale.FormatCount(improved[g]), locale.FormatCount(visits[g]), locale.FormatCount(people[g])},
			})
		}
		c := percentChart("How often do people beat their personal best?",
			l.Text("Share of competitions where a person beat their earlier best %s %s, by how many competitions with a valid result they had reached in the event. A first competition has nothing to beat, so it does not count. Each group has at least %d people, and one person can count several times in the wider groups.",
				EventInSentence(l, e), l.Text(KindName(kind)), minSample), "green", bars)
		c.Head = l.Labels("Competition", "Share with a new best", "New bests", "Competitions", "People")
		last := bars[len(bars)-1]
		c.Observation = l.Text("People set a new best at %s of their second competitions, and at %s of those in the last group (%s).", bars[0].Text, last.Text, last.Name)
		for i, share := range shares {
			c.Rows[i][1] = share
		}
		return c
	}), nil
}

func bestGroupName(g int, l locale.Locale) string {
	if g == len(bestGroups) {
		return locale.FormatCount(bestGroups[g-1]+1) + "+"
	}
	first := 2
	if g > 0 {
		first = bestGroups[g-1] + 1
	}
	if first == bestGroups[g] {
		return l.Text(ordinal(first))
	}
	return locale.FormatCount(first) + "-" + locale.FormatCount(bestGroups[g])
}
