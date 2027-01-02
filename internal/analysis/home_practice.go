package analysis

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func landingPractice(data *snapshot.Snapshot, year int, a landingVisits) []*chart.Chart {
	return Present(newcomerReturn(data, year, a), experienceGain(data, year), eventBreadth(data, year, a.visits))
}

func newcomerReturn(data *snapshot.Snapshot, year int, a landingVisits) *chart.Chart {
	type cohort struct{ eligible, returned int }
	cohorts := map[int]cohort{}
	cutoff := data.ExportDate.UTC().AddDate(0, 0, -90)
	for p, index := range a.first {
		if index == 0 {
			continue
		}
		first := factDate(data.CompetitionDate[index-1])
		if first.After(cutoff) || year != 0 && first.Year() != year {
			continue
		}
		bucket := first.Year()
		if year != 0 {
			bucket = (int(first.Month())-1)/3 + 1
		}
		s := cohorts[bucket]
		s.eligible++
		if a.second[p] > 0 && !factDate(data.CompetitionDate[a.second[p]-1]).After(first.AddDate(0, 0, 90)) {
			s.returned++
		}
		cohorts[bucket] = s
	}
	var bars []chart.Bar
	if year == 0 {
		for i := max(firstChartYear, data.FirstYear); i <= data.LastYear; i++ {
			if s := cohorts[i]; s.eligible >= minSample {
				bars = append(bars, shareBar(strconv.Itoa(i), s.returned, s.eligible))
			}
		}
	} else {
		for i := 1; i <= 4; i++ {
			if s := cohorts[i]; s.eligible >= minSample {
				bars = append(bars, shareBar(strconv.Itoa(i), s.returned, s.eligible))
			}
		}
	}
	if len(bars) == 0 {
		return nil
	}
	note := "Share of first-time competitors who entered a second competition within 90 days, by debut year. Only debuts with 90 days of follow-up in the export count. Each cohort includes at least 100 newcomers."
	if year != 0 {
		note = "Share of first-time competitors who entered a second competition within 90 days, grouped by debut quarter. Follow-up can extend into the next year. Only debuts with 90 days of follow-up in the export count."
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		return newcomerReturnChart(l, bars, note, year)
	})
}

func newcomerReturnChart(l locale.Locale, bars []chart.Bar, note string, year int) *chart.Chart {
	names := make([]string, len(bars))
	s := chart.NewSeries("Returned", len(bars))
	for i, b := range bars {
		names[i], s.Values[i] = b.Name, b.Value
		if year != 0 {
			names[i] = l.Text("Q%s", b.Name)
		}
	}
	c := chart.SizedLines("How often do newcomers come back within 90 days?", l.Text(note), "green",
		names, chart.LocalSeries(l, []chart.Series{s}), chart.LocalPercentScale(l), chart.WideWidth, chart.WideHeight, false)
	c.ID, c.Wide, c.XName = "practice-return", true, "Debut cohort"
	c.Head = l.Labels("Debut cohort", "Returned within 90 days", "Returned", "Eligible newcomers")
	c.Rows = nil
	for i, b := range bars {
		c.Bands[i].Focus = true
		c.Rows = append(c.Rows, append([]string{names[i], b.Text}, b.Row...))
		c.SetTip(i, c.Top, 0, names[i], l.Text("%s returned", l.PercentText(b.Text)),
			l.Text("%s of %s eligible", l.GroupedCount(b.Row[0]), l.GroupedCount(b.Row[1])))
		if len(bars) <= 14 || i%2 == 0 {
			c.Labels = append(c.Labels, chart.Label{X: c.Bands[i].Middle, Y: c.Bottom + 16, Text: names[i]})
		}
	}
	latest := bars[len(bars)-1]
	c.Observation = l.Text("In the latest cohort shown (%s), %s of %s eligible newcomers returned within 90 days.", names[len(names)-1], l.PercentText(latest.Text), l.GroupedCount(latest.Row[1]))
	return c
}

func experienceGain(data *snapshot.Snapshot, year int) *chart.Chart {
	e := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" })
	if e < 0 {
		return nil
	}
	const visits = 5
	type experience struct {
		times [visits]int32
		last  uint32
		n     int
	}
	people := make([]experience, len(data.PersonID))
	from, to := yearResultRange(data, e, year)
	for r := from; r < to; r++ {
		v := data.ResultAverage[r]
		if v <= 0 {
			continue
		}
		p, c := &people[data.ResultPerson[r]], data.ResultCompetition[r]+1
		if p.last != c && p.n < visits {
			p.n++
			p.last = c
		}
		if p.last == c && (p.times[p.n-1] == 0 || v < p.times[p.n-1]) {
			p.times[p.n-1] = v
		}
	}
	var changes [visits - 1][]float64
	for _, p := range people {
		if p.n == visits {
			for i := range changes {
				changes[i] = append(changes[i], 100*float64(p.times[0]-p.times[i+1])/float64(p.times[0]))
			}
		}
	}
	n := len(changes[0])
	if n < minSample {
		return nil
	}
	var bars []chart.Bar
	for i, change := range changes {
		bars = append(bars, signedBar(ordinal(i+2), medianChange(change), "%", locale.FormatCount(n)))
	}
	return localizedFacts("practice-improvement", "How much faster are repeat competitors by visit five?",
		"Median change from each person's first qualifying visit to later visits, using their best 3x3x3 average per competition. All bars use the same people with at least five valid visits in the selected period. Positive values mean faster times.", "green",
		[]string{"Visit", "Median improvement", "Competitors"}, bars, nil,
		func(l locale.Locale, bars []chart.Bar) string {
			return l.Text("At visit five, the median change was %s among %s competitors who reached five qualifying visits. This does not measure time spent practicing.", bars[len(bars)-1].Text, l.Count(n))
		})
}

func eventBreadth(data *snapshot.Snapshot, year int, visits []int) *chart.Chart {
	valid, last := make([]int, len(data.PersonID)), make([]int, len(data.PersonID))
	for e := range data.Events {
		from, to := yearResultRange(data, e, year)
		for r := from; r < to; r++ {
			p := data.ResultPerson[r]
			if data.ResultSingle[r] > 0 && last[p] != e+1 {
				last[p] = e + 1
				valid[p]++
			}
		}
	}
	type bin struct {
		label       string
		max, n, sum int
	}
	bins := []bin{{label: "1", max: 1}, {label: "2 to 4", max: 4}, {label: "5 to 9", max: 9}, {label: "10 or more", max: len(data.CompetitionDate)}}
	for p, n := range visits {
		if n > 0 {
			i := slices.IndexFunc(bins, func(b bin) bool { return n <= b.max })
			bins[i].n++
			bins[i].sum += valid[p]
		}
	}
	var bars []chart.Bar
	for _, b := range bins {
		if b.n >= minSample {
			mean := float64(b.sum) / float64(b.n)
			bars = append(bars, chart.Bar{Name: b.label, Value: mean, Text: fmt.Sprintf("%.1f", mean), Row: []string{locale.FormatCount(b.n)}})
		}
	}
	if len(bars) < 2 {
		return nil
	}
	return localizedFacts("practice-breadth", "Do frequent competitors branch out into more events?",
		"Mean number of distinct events with a valid single, by competitions entered in the period. Competitors without a valid single count as zero. This compares different people, not the same people over time.", "orange",
		[]string{"Competitions entered", "Mean distinct events", "Competitors"}, bars, nil,
		func(l locale.Locale, bars []chart.Bar) string {
			return l.Text("The least frequent group averaged %s events, compared with %s for the most frequent group shown.", bars[0].Text, bars[len(bars)-1].Text)
		})
}
