package analysis

import (
	"cmp"
	"slices"
	"sort"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Everyone gets the same years to try an event, or recent newcomers would look quicker.
const entryYears = 5

func eventEntry(data *snapshot.Snapshot, uses []eventUse) *chart.Chart {
	until := yearsAgo(data, entryYears)
	added := make([]uint32, len(data.Events)) // date of the first result
	for e := range data.Events {
		if from, to := data.EventResults(e); from < to {
			added[e] = data.CompetitionDate[data.ResultCompetition[from]]
		}
	}
	type career struct {
		debut, last, visits uint32
		tried               uint64 // a bit per event
	}
	people := make([]career, len(data.PersonID))
	waits := make([][]int, len(data.Events))
	// By competition, and competitions are sorted by date.
	for _, r := range ResultsByCompetition(data) {
		p, competition := &people[data.ResultPerson[r]], data.ResultCompetition[r]+1
		date := data.CompetitionDate[competition-1]
		if p.last == 0 {
			p.debut = date
		}
		if p.last != competition {
			p.last = competition
			p.visits++
		}
		if p.debut > until || date > p.debut+entryYears*10000 {
			continue
		}
		e := sort.Search(len(data.Events), func(i int) bool { return data.EventStart[i+1] > r })
		if p.tried&(1<<e) == 0 {
			p.tried |= 1 << e
			// Nobody could enter an event before it was added.
			if p.debut >= added[e] {
				waits[e] = append(waits[e], int(p.visits))
			}
		}
	}
	type entry struct {
		event         snapshot.Event
		median        float64
		debut, people int
	}
	var entries []entry
	for e, visits := range waits {
		if len(visits) < minSample || uses[e].recent == 0 {
			continue
		}
		slices.Sort(visits)
		n := len(visits)
		entries = append(entries, entry{data.Events[e], float64(visits[(n-1)/2]+visits[n/2]) / 2, sort.SearchInts(visits, 2), n})
	}
	if len(entries) < 2 {
		return nil
	}
	share := func(e entry) float64 { return 100 * float64(e.debut) / float64(e.people) }
	slices.SortStableFunc(entries, func(a, b entry) int {
		return cmp.Or(cmp.Compare(a.median, b.median), cmp.Compare(share(b), share(a)))
	})
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, e := range entries {
			bars = append(bars, chart.Bar{
				Name: l.Text(factEvent(e.event)), Icon: e.event.ID, Value: e.median, Text: l.Decimal(strconv.FormatFloat(e.median, 'f', -1, 64)),
				Tip: []string{l.Text("median competition"), l.Text("%s of %s people at their first one", l.Count(e.debut), l.Count(e.people))},
				Row: []string{locale.Percent(share(e), e.debut), locale.FormatCount(e.people)},
			})
		}
		c := factBars("first-entry", "How long do people wait to try each event?",
			l.Text("Which competition of their career was the first where people entered each event; 1 is their debut. The bars show the median among everyone who debuted at least five years ago and entered the event within five years of their debut. Each event needs at least %d of them.", minSample),
			"blue", l.Labels("Event", "Median competition", "Share entering at debut", "People"), bars)
		for i, e := range entries {
			c.Rows[i][1] = strconv.FormatFloat(e.median, 'f', -1, 64)
		}
		// Events that most people enter at debut say nothing about waiting.
		waited := max(0, slices.IndexFunc(bars[:len(bars)-1], func(b chart.Bar) bool { return b.Value > 1 }))
		first, last := bars[waited], bars[len(bars)-1]
		c.Observation = l.Text("Half of the people who entered %s had done so by competition number %s. For %s, it took until number %s.", first.Name, first.Text, last.Name, last.Text)
		return c
	})
}
