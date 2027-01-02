package analysis

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func firstTimers(data *snapshot.Snapshot, sizes []int) *chart.Chart {
	debut, _ := careers(data)
	newcomers := make([]int, len(sizes))
	for _, c := range debut {
		if int(c) < len(newcomers) {
			newcomers[c]++
		}
	}
	first, names := chartYears(data)
	byYear, none := make([][]float64, len(names)), make([]int, len(names))
	for c, n := range sizes {
		y := int(data.CompetitionDate[c]/10000) - first
		if n == 0 || y < 0 || y >= len(byYear) {
			continue
		}
		byYear[y] = append(byYear[y], 100*float64(newcomers[c])/float64(n))
		if newcomers[c] == 0 {
			none[y]++
		}
	}
	type yearShare struct {
		year, competitions, none int
		median                   float64
	}
	var years []yearShare
	highest := 0
	for y, shares := range byYear {
		if len(shares) < minYearCompetitions {
			continue
		}
		slices.Sort(shares)
		n := len(shares)
		years = append(years, yearShare{first + y, n, none[y], (shares[(n-1)/2] + shares[n/2]) / 2})
		if last := len(years) - 1; years[last].median > years[highest].median {
			highest = last
		}
	}
	if len(years) < 2 || years[highest].median == 0 {
		return nil
	}
	median := func(y yearShare) string { return fmt.Sprintf("%.1f%%", y.median) }
	without := func(y yearShare) string { return locale.Percent(100*float64(y.none)/float64(y.competitions), y.none) }
	last, peak := years[len(years)-1], years[highest]
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, y := range years {
			bars = append(bars, chart.Bar{Name: strconv.Itoa(y.year), Value: y.median, Text: l.PercentText(median(y)),
				Tip: []string{l.Text("at their first competition"), l.Text("%s of competitions had nobody new", l.PercentText(without(y))), l.Text("%s competitions", l.Count(y.competitions))},
				Row: []string{without(y), locale.FormatCount(y.competitions)}})
		}
		note := l.Text("Share of competitors at each competition who had never competed before. The bar is the median across the competitions of the year, so a large one counts as much as a small one. Each year needs at least %d competitions.", minYearCompetitions)
		if last.year == data.LastYear {
			unfinished := localUnfinishedYear(l, data)
			note += unfinished
			bars[len(bars)-1].Faint = unfinished != ""
		}
		c := percentChart("How many people at a competition are there for the first time?", note, "orange", bars)
		c.Head = l.Labels("Year", "Median share of first-timers", "Competitions without first-timers", "Competitions")
		chart.HorizontalColumns(c)
		c.Observation = l.Text("In %d, first-timers were %s of a typical competition, and %s of competitions had none. The highest share was %s, in %d.",
			last.year, l.PercentText(median(last)), l.PercentText(without(last)), l.PercentText(median(peak)), peak.year)
		for i, y := range years {
			c.Rows[i][1] = median(y)
		}
		return c
	})
}
