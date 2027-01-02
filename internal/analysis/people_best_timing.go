package analysis

import (
	"fmt"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	stoppedYears = 3
	minAverages  = 10 // competitions with a valid average
	careerParts  = 10
)

func bestTiming(data *snapshot.Snapshot, event int) *chart.Chart {
	type career struct {
		best              int32
		first, last, when uint32 // competitions, plus one
		visits            int
	}
	people := make([]career, len(data.PersonID))
	// Results are sorted by competition, and competitions by date.
	from, to := data.EventResults(event)
	for r := from; r < to; r++ {
		v := data.ResultAverage[r]
		if v <= 0 {
			continue
		}
		c, competition := &people[data.ResultPerson[r]], data.ResultCompetition[r]+1
		if c.first == 0 {
			c.first = competition
		}
		if c.last != competition {
			c.last = competition
			c.visits++
		}
		if c.best == 0 || v < c.best {
			c.best, c.when = v, competition
		}
	}
	_, lastVisit := careers(data)
	stopped := yearsAgo(data, stoppedYears)
	var parts [careerParts]int
	total, atEnd := 0, 0
	for p, c := range people {
		if c.visits < minAverages || data.CompetitionDate[lastVisit[p]] > stopped {
			continue
		}
		day := func(competition uint32) int {
			return int(factDate(data.CompetitionDate[competition-1]).Unix() / 86400)
		}
		first, length := day(c.first), day(c.last)-day(c.first)
		if length == 0 {
			continue
		}
		parts[min(careerParts-1, careerParts*(day(c.when)-first)/length)]++
		total++
		if c.when == c.last {
			atEnd++
		}
	}
	if total < minSample {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		half := 0
		for i, n := range parts {
			if i < careerParts/2 {
				half += n
			}
			step := 100 / careerParts
			share := 100 * float64(n) / float64(total)
			bars = append(bars, chart.Bar{Name: fmt.Sprintf("%d-%d", i*step, (i+1)*step), Value: share, Text: l.Percentage(share, n),
				Tip: []string{l.Text("%s of %s people", l.Count(n), l.Count(total))}, Row: []string{locale.FormatCount(n)}})
		}
		c := factBars("best-timing", "When in a career do people set their best average?",
			l.Text("For people who have not competed in the last three years and had a valid 3x3 average at %d or more competitions: %s people. The time from their first to their last average is split into ten equal parts, and the bars show the part when their best one came.", minAverages, l.Count(total)),
			"green", l.Labels("Percent of the career elapsed", "Share of people", "People"), bars)
		c.XName = "Percent of the career elapsed"
		c.Height += 16
		for i, n := range parts {
			c.Rows[i][1] = locale.Percent(100*float64(n)/float64(total), n)
		}
		share := func(n int) string { return l.Percentage(100*float64(n)/float64(total), n) }
		c.Observation = l.Text("%s set their best average in the last tenth of their career, and %s in the first half. For %s it came at the very last competition where they had an average.",
			bars[careerParts-1].Text, share(half), share(atEnd))
		return c
	})
}
