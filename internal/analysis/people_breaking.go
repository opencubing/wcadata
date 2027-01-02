package analysis

import (
	"fmt"
	"math"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Seconds, for 3x3x3.
var breakLimits = []int{20, 15, 10}

const (
	breakYears = 5
	breakStep  = 3 // months between points
)

// Including people who stopped keeps the lines from describing only the most persistent.
func breakingBarriers(data *snapshot.Snapshot, event int) *chart.Chart {
	const months = 12 * breakYears
	type career struct {
		date  uint32
		best  int32 // on the first date
		month [3]int
	}
	careers := make([]career, len(data.PersonID))
	from, to := data.EventResults(event)
	// Results are sorted by competition, and competitions by date.
	for r := from; r < to; r++ {
		average := data.ResultAverage[r]
		if average <= 0 {
			continue
		}
		c, date := &careers[data.ResultPerson[r]], data.CompetitionDate[data.ResultCompetition[r]]
		if c.date == 0 {
			c.date, c.best = date, average
		} else if c.date == date {
			c.best = min(c.best, average)
		}
		for i, limit := range breakLimits {
			if c.date != date && c.month[i] == 0 && int(average) < 100*limit {
				c.month[i] = monthsAfter(c.date, date)
			}
		}
	}
	deadline := yearsAgo(data, breakYears)
	eligible := make([]int, len(breakLimits))
	reached := make([][months + 1]int, len(breakLimits)) // by month, then up to that month
	for _, c := range careers {
		if c.date == 0 || c.date > deadline {
			continue
		}
		for i, limit := range breakLimits {
			if int(c.best) < 100*limit {
				continue
			}
			eligible[i]++
			if m := c.month[i]; m > 0 && m <= months {
				reached[i][m]++
			}
		}
	}
	half := make([]int, len(breakLimits))
	var all []chart.Series
	for i := range breakLimits {
		if eligible[i] < minSample {
			return nil
		}
		for m := 1; m <= months; m++ {
			reached[i][m] += reached[i][m-1]
		}
		if reached[i][months] == 0 {
			return nil
		}
		for 2*reached[i][half[i]] < reached[i][months] {
			half[i]++
		}
		s := chart.NewSeries("", months/breakStep)
		for j := range s.Values {
			s.Values[j] = 100 * float64(reached[i][(j+1)*breakStep]) / float64(eligible[i])
		}
		all = append(all, s)
	}
	raw := func(i, m int) string {
		return locale.Percent(100*float64(reached[i][m])/float64(eligible[i]), reached[i][m])
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		names := make([]string, months/breakStep)
		for j := range names {
			names[j] = l.Text("%d months", (j+1)*breakStep)
		}
		lines := make([]chart.Series, len(all))
		for i, limit := range breakLimits {
			lines[i] = chart.Series{Name: l.Text("Under %s", strconv.Itoa(limit)+" s"), Values: all[i].Values}
		}
		c := chart.SizedLines("How long does it take to break 20, 15 and 10 seconds?",
			l.Text("Share of people with a 3x3 average under each barrier, by months since their first valid average. Each line counts only people who started above that barrier at least five years ago: %s, %s and %s people. Those who stopped competing stay in the total.",
				l.Count(eligible[0]), l.Count(eligible[1]), l.Count(eligible[2])),
			"blue", names, lines, chart.Scale{
				Text: func(v float64) string { return l.PercentText(locale.Percent(v, int(math.Ceil(v)))) },
				Axis: func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", v)) },
				Step: chart.AxisStep,
			}, chart.WideWidth, chart.WideHeight, false)
		c.Wide, c.XName = true, "Months since first average"
		c.Head[0] = l.Text(c.XName)
		for i := range lines {
			c.Head = append(c.Head, lines[i].Name+" ("+l.Text("people")+")")
		}
		for j := range c.Rows {
			m := (j + 1) * breakStep
			c.Rows[j] = []string{strconv.Itoa(m)}
			for i := range lines {
				c.Rows[j] = append(c.Rows[j], raw(i, m))
			}
			for i := range lines {
				c.Rows[j] = append(c.Rows[j], locale.FormatCount(reached[i][m]))
			}
			if m%12 == 0 {
				c.Labels = append(c.Labels, chart.Label{X: c.Bands[j].Middle, Y: c.Bottom + 16, Text: strconv.Itoa(m)})
			}
		}
		end := func(i int) string { return l.PercentText(raw(i, months)) }
		c.Observation = l.Text("Within five years, %s broke 20 seconds, %s broke 15 and %s broke 10. Half of those who made it had done so by month %d, %d and %d.",
			end(0), end(1), end(2), half[0], half[1], half[2])
		return c
	})
}

// A started month counts as a whole one. Both dates are YYYYMMDD.
func monthsAfter(start, date uint32) int {
	months := (int(date/10000)-int(start/10000))*12 + int(date/100%100) - int(start/100%100)
	if date%100 > start%100 {
		months++
	}
	return months
}
