package web

import (
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// The last year before the pandemic stopped competitions.
const baseYear = 2019

type eventUse struct {
	base, recent   int // people in baseYear and in the last twelve months
	rounds, failed int // results with an attempt, and those without a valid one
}

func eventUses(data *snapshot.Snapshot) []eventUse {
	uses := make([]eventUse, len(data.Events))
	yearAgo := yearsAgo(data, 1)
	for i := range uses {
		u := &uses[i]
		base, recent := make([]bool, len(data.PersonID)), make([]bool, len(data.PersonID))
		from, to := data.EventResults(i)
		for r := from; r < to; r++ {
			switch single := data.ResultSingle[r]; {
			case single > 0:
				u.rounds++
			case single == -1: // DNF
				u.rounds++
				u.failed++
			}
			p, date := data.ResultPerson[r], data.CompetitionDate[data.ResultCompetition[r]]
			if date/10000 == baseYear && !base[p] {
				base[p] = true
				u.base++
			}
			if date > yearAgo && !recent[p] {
				recent[p] = true
				u.recent++
			}
		}
	}
	return uses
}

func growingEvents(data *snapshot.Snapshot, uses []eventUse) *chart {
	var bars []bar
	for i, u := range uses {
		if u.base > 0 && u.recent > u.base {
			growth := 100 * float64(u.recent-u.base) / float64(u.base)
			b := growthBar(data.Events[i].Name, growth, u.base, fmt.Sprintf("in %d", baseYear), u.recent, "in the last 12 months")
			b.Icon = data.Events[i].ID
			bars = append(bars, b)
		}
	}
	if len(bars) == 0 {
		return nil
	}
	sortBars(bars)
	c := percentChart("Which events are growing?",
		fmt.Sprintf("How many more people competed in the last 12 months than in %d, before the pandemic. Only events that grew.", baseYear), "orange", bars)
	c.Head = []string{"Event", "Growth", fmt.Sprintf("People in %d", baseYear), "Last 12 months"}
	return c
}

func failedRounds(data *snapshot.Snapshot, uses []eventUse) *chart {
	var bars []bar
	for i, u := range uses {
		if u.recent == 0 || u.rounds == 0 {
			continue
		}
		share := 100 * float64(u.failed) / float64(u.rounds)
		text := percent(share, u.failed)
		bars = append(bars, bar{
			Name: data.Events[i].Name, Value: share, Text: text, Icon: data.Events[i].ID,
			Tip: []string{"of results", formatCount(u.failed) + " failed", formatCount(u.rounds) + " in total"},
			Row: []string{formatCount(u.failed), formatCount(u.rounds)},
		})
	}
	if len(bars) == 0 {
		return nil
	}
	sortBars(bars)
	c := percentChart("Where do people fail the most?", "Share of the times that someone took part in a round and did not complete a single attempt.", "orange", bars)
	c.Head = []string{"Event", "Share", "Failed", "Total"}
	return c
}

func sortBars(bars []bar) {
	slices.SortStableFunc(bars, func(a, b bar) int { return descending(a.Value, b.Value) })
}
