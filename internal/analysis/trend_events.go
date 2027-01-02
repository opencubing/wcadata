package analysis

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	minYearCompetitions = 20
	fewEvents           = 4
)

func eventsPerCompetition(data *snapshot.Snapshot) *chart.Chart {
	events := make([]int, len(data.CompetitionDate))
	for e := range data.Events {
		from, to := data.EventResults(e)
		// Results of an event are sorted by competition.
		for r := from; r < to; r++ {
			if r == from || data.ResultCompetition[r] != data.ResultCompetition[r-1] {
				events[data.ResultCompetition[r]]++
			}
		}
	}
	first, names := chartYears(data)
	byYear := make([][]int, len(names))
	for c, n := range events {
		if y := int(data.CompetitionDate[c]/10000) - first; n > 0 && y >= 0 && y < len(byYear) {
			byYear[y] = append(byYear[y], n)
		}
	}
	type yearEvents struct {
		year, competitions, few int
		mean, median            float64
	}
	var years []yearEvents
	highest := 0
	for y, counts := range byYear {
		if len(counts) < minYearCompetitions {
			continue
		}
		slices.Sort(counts)
		total, few := 0, 0
		for _, n := range counts {
			total += n
			if n <= fewEvents {
				few++
			}
		}
		n := len(counts)
		years = append(years, yearEvents{first + y, n, few, float64(total) / float64(n), float64(counts[(n-1)/2]+counts[n/2]) / 2})
		if last := len(years) - 1; years[last].mean > years[highest].mean {
			highest = last
		}
	}
	if len(years) < 2 {
		return nil
	}
	mean := func(y yearEvents) string { return fmt.Sprintf("%.1f", y.mean) }
	few := func(y yearEvents) string { return locale.Percent(100*float64(y.few)/float64(y.competitions), y.few) }
	last, peak := years[len(years)-1], years[highest]
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, y := range years {
			bars = append(bars, chart.Bar{Name: strconv.Itoa(y.year), Value: y.mean, Text: l.Decimal(mean(y)),
				Tip: []string{l.Text("events on average"), l.Text("%s with four events or fewer", l.PercentText(few(y))), l.Text("%s competitions", l.Count(y.competitions))},
				Row: []string{strconv.FormatFloat(y.median, 'f', -1, 64), few(y), locale.FormatCount(y.competitions)}})
		}
		note := l.Text("Average number of different events with results at each competition, by year. Events that no longer exist count in the years when they were held. Each year needs at least %d competitions.", minYearCompetitions)
		if last.year == data.LastYear {
			unfinished := localUnfinishedYear(l, data)
			note += unfinished
			bars[len(bars)-1].Faint = unfinished != ""
		}
		c := chart.Bars("How many events does a competition hold?", note, bars, chart.AxisStep(peak.mean))
		c.Color, c.Head = "blue", l.Labels("Year", "Average events", "Median events", "Share with four events or fewer", "Competitions")
		chart.HorizontalColumns(c)
		c.Observation = l.Text("In %d, competitions averaged %s events, and %s of them held four or fewer. The highest average was %s, in %d.",
			last.year, l.Decimal(mean(last)), l.PercentText(few(last)), l.Decimal(mean(peak)), peak.year)
		for i, y := range years {
			c.Rows[i][1] = mean(y)
		}
		return c
	})
}
