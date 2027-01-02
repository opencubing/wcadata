package web

import (
	"fmt"
	"math"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Share of the people of the last complete year whose time becomes a round limit.
var barrierShares = []float64{2, 10, 30}

// A year with fewer people cannot place them on a percent scale.
const minBarrierPeople = 100

var percentLines = scale{
	name:  "percent",
	value: func(v float64) float64 { return v },
	text:  func(v float64) string { return fmt.Sprintf("%.1f%%", v) },
	axis:  func(v float64) string { return locale.FormatCount(int(v)) + "%" },
	step:  func(highest float64) float64 { return max(1, axisStep(highest)) },
}

// The best result of each person in the year, in order.
func yearResults(data *snapshot.Snapshot, event int, kind snapshot.Kind, year int) ([]int32, error) {
	ranking, err := data.Ranking(event, kind, year)
	if err != nil {
		return nil, err
	}
	return worldResults(data, ranking, kind), nil
}

// The round times closest to each share of the people, in order. stored is in order.
func barrierLimits(stored []int32) []int {
	var limits []int
	for _, share := range barrierShares {
		i := min(int(share/100*float64(len(stored))), len(stored)-1)
		limit := roundTime(float64(stored[i]))
		if len(limits) == 0 || limit > limits[len(limits)-1] {
			limits = append(limits, limit)
		}
	}
	return limits
}

// Whole seconds under 20, fives under a minute and a half, quarters of a minute beyond.
func roundTime(cs float64) int {
	step := 100.0
	if cs >= 9000 {
		step = 1500
	} else if cs >= 2000 {
		step = 500
	}
	return max(int(math.Round(cs/step)), 1) * int(step)
}

func limitName(limit int) string {
	return "Under " + limitTime(limit)
}

func limitTime(limit int) string {
	if limit < 6000 {
		return strconv.FormatFloat(float64(limit)/100, 'f', -1, 64) + " s"
	}
	return clock(float64(limit) / 100)
}

// The share of the people of each year under a few round times.
func barriers(data *snapshot.Snapshot, event int) (*chart, error) {
	e := data.Events[event]
	if e.Format != "time" {
		return nil, nil
	}
	kind, err := usualKind(data, event)
	if err != nil {
		return nil, err
	}
	last, limits, err := referenceBarriers(data, event, kind)
	if err != nil || len(limits) < 2 {
		return nil, err
	}
	first, years := eventYears(data, event)
	totals := make([]int, len(years))
	under := make([][]int, len(limits))
	all := make([]series, len(limits))
	for i, limit := range limits {
		all[i] = newSeries(limitName(limit), len(years))
		under[i] = make([]int, len(years))
	}
	for j := range years {
		stored, err := yearResults(data, event, kind, first+j)
		if err != nil {
			return nil, err
		}
		if len(stored) < minBarrierPeople {
			continue
		}
		totals[j] = len(stored)
		for i, limit := range limits {
			n := underLimit(stored, limit)
			under[i][j] = n
			all[i].values[j] = 100 * float64(n) / float64(len(stored))
		}
	}
	c := localizedChart(func(l locale.Locale) *chart {
		note := l.Text("For each year, the share of competitors whose best %s %s was faster than each threshold. The thresholds stay fixed across all years.",
			l.Text(shortEvent(e)), l.Text(kindName(kind)))
		metrics := make([]series, len(all))
		for i, limit := range limits {
			metrics[i] = series{l.Text("Under %s", l.Decimal(limitTime(limit))), all[i].values}
		}
		c := linesChart("How many people are this fast?", note+localUnfinishedYear(l, data), "blue", years, metrics, percentScale(l), analysisWidth, wideHeight, false)
		c.ID, c.Name, c.XName, c.Wide = "barriers", "This fast", "Year", true
		c.Head[0] = l.Text("Year")
		for i, limit := range limits {
			c.Head[i+1] = l.Text("Under %s", limitTime(limit))
		}
		c.Head = append(c.Head, l.Text("People"))
		labelYears(c, first)
		if j := last - first; j >= 0 && j < len(totals) && totals[j] > 0 {
			i := len(limits) / 2
			c.Observation = l.Text("In %d, %s of %s competitors with a valid result (%s) broke the %s threshold.",
				last, l.Count(under[i][j]), l.Count(totals[j]), l.Percentage(all[i].values[j], under[i][j]), l.Decimal(limitTime(limits[i])))
		}

		for j, name := range years {
			tip, row := []string{name}, []string{name}
			total := "none"
			if totals[j] > 0 {
				tip[0] = name + ": " + l.Text("%s people", l.Count(totals[j]))
				total = locale.FormatCount(totals[j])
			}
			for i, metric := range metrics {
				text := "none"
				if v := metric.values[j]; !math.IsNaN(v) {
					n := under[i][j]
					tip = append(tip, fmt.Sprintf("%s: %s (%s)", metric.name, l.Percentage(v, n), l.Count(n)))
					text = fmt.Sprintf("%s (%s)", locale.Percent(v, n), locale.FormatCount(n))
				}
				row = append(row, text)
			}
			c.setTip(j, c.Top, 0, tip...)
			c.Rows[j] = append(row, total)
		}
		return c
	})
	return c, nil
}

func referenceBarriers(data *snapshot.Snapshot, event int, kind snapshot.Kind) (int, []int, error) {
	last := data.LastYear
	if unfinishedYear(data) != "" {
		last--
	}
	stored, err := yearResults(data, event, kind, last)
	if err != nil || len(stored) < minBarrierPeople {
		return last, nil, err
	}
	return last, barrierLimits(stored), nil
}

func underLimit(stored []int32, limit int) int {
	n := 0
	for _, v := range stored {
		if int(v) < limit {
			n++
		}
	}
	return n
}
