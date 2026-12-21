package web

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func firstTimers(data *snapshot.Snapshot, sizes []int) *chart {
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
	without := func(y yearShare) string { return percent(100*float64(y.none)/float64(y.competitions), y.none) }
	last, peak := years[len(years)-1], years[highest]
	return localizedChart(func(l locale) *chart {
		var bars []bar
		for _, y := range years {
			bars = append(bars, bar{Name: strconv.Itoa(y.year), Value: y.median, Text: l.percentText(median(y)),
				Tip: []string{l.text("at their first competition"), l.text("%s of competitions had nobody new", l.percentText(without(y))), l.text("%s competitions", l.count(y.competitions))},
				Row: []string{without(y), formatCount(y.competitions)}})
		}
		note := l.text("Share of competitors at each competition who had never competed before. The bar is the median across the competitions of the year, so a large one counts as much as a small one. Each year needs at least %d competitions.", minYearCompetitions)
		if last.year == data.LastYear {
			unfinished := l.unfinishedYear(data)
			note += unfinished
			bars[len(bars)-1].Faint = unfinished != ""
		}
		c := percentChart("How many people at a competition are there for the first time?", note, "orange", bars)
		c.Head = l.labels("Year", "Median share of first-timers", "Competitions without first-timers", "Competitions")
		horizontalColumns(c)
		c.Observation = l.text("In %d, first-timers were %s of a typical competition, and %s of competitions had none. The highest share was %s, in %d.",
			last.year, l.percentText(median(last)), l.percentText(without(last)), l.percentText(median(peak)), peak.year)
		for i, y := range years {
			c.Rows[i][1] = median(y)
		}
		return c
	})
}
