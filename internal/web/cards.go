package web

import (
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func eventYears(data *snapshot.Snapshot, event int) (first int, names []string) {
	first, names = chartYears(data)
	from, to := data.EventResults(event)
	if from == to {
		return first, nil
	}
	// Results are sorted by date.
	if start := int(data.CompetitionDate[data.ResultCompetition[from]] / 10000); start > first {
		return start, names[start-first:]
	}
	return first, names
}

const minYearPeople = 10

func speedChart(data *snapshot.Snapshot, event int) (*chart, error) {
	first, years, all, s, err := speedData(data, event)
	if err != nil || len(all) == 0 {
		return nil, err
	}
	e := data.Events[event]
	return speedCard(e, first, years, all, s, func(l locale.Locale) string { return localUnfinishedYear(l, data) }), nil
}

func speedData(data *snapshot.Snapshot, event int) (first int, years []string, all []series, s scale, err error) {
	first, years = eventYears(data, event)
	results := make([][]int32, len(years))
	for i := range years {
		ranking, err := data.Ranking(event, snapshot.Single, first+i)
		if err != nil {
			return 0, nil, nil, s, err
		}
		results[i] = worldResults(data, ranking, snapshot.Single)
	}
	first, years, all, s = speedSeries(data.Events[event], first, results)
	return first, years, all, s, nil
}

func speedTitle(e snapshot.Event) string {
	if e.Format == "time" {
		return "Speed"
	}
	return "Results"
}

func speedNote(l locale.Locale, e snapshot.Event, s scale) string {
	better := "Lower is better."
	if e.Format == "time" {
		better = "Lower is faster."
	} else if e.Format == "multi" {
		better = "Higher is better."
	}
	return l.Text("Compare the leading and median %s singles each year, in %s. Each competitor contributes their best single. %s",
		eventInSentence(l, e), l.Text(s.name), l.Text(better))
}

func worldResults(data *snapshot.Snapshot, ranking snapshot.Ranking, kind snapshot.Kind) []int32 {
	var results []int32
	for i, result := range ranking.Result {
		if ranking.WorldBest(i) {
			results = append(results, data.Values(kind)[result])
		}
	}
	return results
}

// results has the best single of each person in each year from first, in order.
func speedSeries(e snapshot.Event, first int, results [][]int32) (int, []string, []series, scale) {
	most := 0
	for _, r := range results {
		most = max(most, len(r))
	}
	if most < minYearPeople {
		return first, nil, nil, scale{}
	}
	// The first years of some events are the slow attempts of very few.
	for len(results[0]) < minYearPeople {
		first, results = first+1, results[1:]
	}
	years := yearNames(first, len(results))
	best := newSeries("Best", len(years))
	if e.Format == "time" {
		best.name = "Fastest"
	}
	median := newSeries("Median", len(years))
	slowest := 0.0
	for i, r := range results {
		if len(r) < minYearPeople {
			continue
		}
		best.values[i], median.values[i] = float64(r[0]), float64(r[len(r)/2])
		slowest = max(slowest, median.values[i])
	}
	all := []series{best}
	for _, place := range []int{1000, 100, 10} {
		if most < 2*place {
			continue
		}
		s := newSeries(locale.FormatCount(place)+"th", len(years))
		for i, r := range results {
			// With fewer people, this place says how many there were and not how fast.
			if len(r) >= 2*place {
				s.values[i] = float64(r[place-1])
			}
		}
		all = append(all, s)
		break
	}
	all = append(all, median)
	s := scaleOf(e, snapshot.Single, slowest)
	for _, line := range all {
		for i, v := range line.values {
			if !math.IsNaN(v) {
				line.values[i] = s.value(v)
			}
		}
	}
	return first, years, all, s
}

func speedLines(e snapshot.Event, first int, results [][]int32) *chart {
	first, years, all, s := speedSeries(e, first, results)
	if len(all) == 0 {
		return nil
	}
	return speedCard(e, first, years, all, s, nil)
}

func speedCard(e snapshot.Event, first int, years []string, all []series, s scale, lastYearNote func(locale.Locale) string) *chart {
	return localizedChart(func(l locale.Locale) *chart {
		note := speedNote(l, e, s)
		if lastYearNote != nil {
			note += lastYearNote(l)
		}
		metrics := localSeries(l, all)
		if len(metrics) == 3 {
			if place := l.Messages["Single position "+all[1].name]; place != "" {
				metrics[1].name = place
			}
		}
		c := lineChart(speedTitle(e), note, "blue", years, metrics, localScale(l, s))
		c.ID, c.Kind, c.Head[0] = "speed", kindName(snapshot.Single), l.Text("Year")
		labelYears(c, first)
		c.setSeriesRows(all, s.text)
		return c
	})
}

// Seconds for times, and moves or points for the rest.
var levelWidths = []float64{1, 2, 5, 10, 15, 20, 30, 60, 120, 300, 600, 1200}

func levelChart(data *snapshot.Snapshot, event int) (*chart, error) {
	kind, err := usualKind(data, event)
	if err != nil {
		return nil, err
	}
	ranking, err := data.Ranking(event, kind, 0)
	if err != nil {
		return nil, err
	}
	return levelColumns(data.Events[event], kind, worldResults(data, ranking, kind)), nil
}

// stored has the best result of each person, in order.
func levelColumns(e snapshot.Event, kind snapshot.Kind, stored []int32) *chart {
	const last = 12
	if len(stored) == 0 {
		return nil
	}
	s := scaleOf(e, kind, float64(stored[len(stored)*4/5]))
	results := make([]float64, len(stored))
	for i, v := range stored {
		results[i] = s.value(float64(v))
	}
	slices.Sort(results) // points go the other way

	// Most people must fit in the columns before the last one.
	most, highest := results[len(results)*4/5], results[len(results)-1]
	var width, start float64
	for _, width = range levelWidths {
		start = math.Floor(results[0]/width) * width
		if (most-start)/width < last {
			break
		}
	}
	columns := min(last, int((highest-start)/width)) + 1
	counts := make([]int, columns)
	for _, v := range results {
		counts[min(int((v-start)/width), columns-1)]++
	}

	// Points and moves are whole numbers, so a group ends before the next one.
	whole := e.Format == "multi" || e.Format == "number" && kind == snapshot.Single
	open := start+float64(columns)*width <= highest
	return localizedChart(func(l locale.Locale) *chart {
		names, csvNames := make([]string, columns), make([]string, columns)
		var labels []label
		for i := range names {
			from := start + float64(i)*width
			to, x := from+width, float64(i)
			if whole {
				to, x = to-1, x+0.5
			}
			raw := s.axis(from)
			text := l.Decimal(raw)
			unit := ""
			if !s.minutes {
				unit = " " + l.Text(s.name)
			}
			switch {
			case open && i == columns-1:
				names[i], csvNames[i] = l.Text("%s or more", text+unit), l.Text("%s or more", raw+unit)
				text, x = text+"+", float64(i)+0.5
			case from == to:
				if from == 1 && !s.minutes {
					unit = " " + l.Text(strings.TrimSuffix(s.name, "s"))
				}
				names[i], csvNames[i] = text+unit, raw+unit
			default:
				end := s.axis(to)
				names[i], csvNames[i] = l.Text("%s to %s", text, l.Decimal(end)+unit), l.Text("%s to %s", raw, end+unit)
			}
			if i%2 == 0 {
				const axisCharWidth = 8
				middle := columnInset + x*(chartWidth-2*columnInset)/float64(columns)
				halfWidth := float64(len(text)) * axisCharWidth / 2
				middle = min(chartWidth-halfWidth, max(halfWidth, middle))
				labels = append(labels, label{round(middle), chartHeight - 6, text})
			}
		}

		groups := l.Text(", in %s", l.Text(s.name))
		switch {
		case s.minutes && width > 60:
			groups = l.Text(", in groups of %g minutes", width/60)
		case s.minutes:
			groups = l.Text(", in groups of %g seconds", width)
		case width > 1:
			groups = l.Text(", in groups of %g %s", width, l.Text(s.name))
		}
		note := l.Text("Distribution of competitors by their all-time best %s %s%s. Each person is counted once.", eventInSentence(l, e), l.Text(kindName(kind)), groups)
		c := localColumnChart(l, "Level", note, "orange", names, counts, l.Text("People"))
		c.ID, c.Kind, c.Head[0], c.Labels = "level", kindName(kind), l.Text("Best "+kindName(kind)), labels
		for i := range names {
			c.Rows[i][0] = csvNames[i]
		}
		return c
	})
}

// A bit for each year. The lowest one is the first.
func peopleByYear(data *snapshot.Snapshot, from, to, first int) []uint64 {
	competed := make([]uint64, len(data.PersonID))
	for i := from; i < to; i++ {
		if y := int(data.CompetitionDate[data.ResultCompetition[i]]/10000) - first; y >= 0 {
			competed[data.ResultPerson[i]] |= 1 << y
		}
	}
	return competed
}

func addYears(counts []int, competed uint64) {
	for ; competed != 0; competed &= competed - 1 {
		counts[bits.TrailingZeros64(competed)]++
	}
}

func growthChart(data *snapshot.Snapshot, event int) *chart {
	first, years := eventYears(data, event)
	if len(years) == 0 {
		return nil
	}
	from, to := data.EventResults(event)
	counts := make([]int, len(years))
	for _, competed := range peopleByYear(data, from, to, first) {
		addYears(counts, competed)
	}
	e := data.Events[event]
	return growthCard(data, func(l locale.Locale) string {
		return l.Text("Annual participation in %s. Each person counts once per year, even if they did not record a valid result.", eventInSentence(l, e))
	}, first, counts)
}

func growthColumns(data *snapshot.Snapshot, note string, first int, counts []int) *chart {
	return growthCard(data, func(l locale.Locale) string { return l.Text(note) }, first, counts)
}

func growthCard(data *snapshot.Snapshot, note func(locale.Locale) string, first int, counts []int) *chart {
	return yearCard(data, "growth", "Growth", note, "green", first, counts, "People")
}

func yearCard(data *snapshot.Snapshot, id, title string, note func(locale.Locale) string, color string, first int, counts []int, unit string) *chart {
	names := yearNames(first, len(counts))
	return localizedChart(func(l locale.Locale) *chart {
		unfinished := localUnfinishedYear(l, data)
		c := localColumnChart(l, title, note(l)+unfinished, color, names, counts, l.Text(unit))
		c.ID, c.Head[0] = id, l.Text("Year")
		c.Columns[len(c.Columns)-1].Faint = unfinished != ""
		labelYears(c, first)
		return c
	})
}
func labelYears(c *chart, first int) {
	every := 5
	if len(c.Bands) <= 6 {
		every = 1
	}
	for i, b := range c.Bands {
		if y := first + i; y%every == 0 {
			c.Labels = append(c.Labels, label{b.Middle, c.Bottom + 16, strconv.Itoa(y)})
		}
	}
}

func yearBars(data *snapshot.Snapshot, title, note, color string, years []string, counts []int, things string) *chart {
	var bars []bar
	for i, n := range counts {
		bars = append(bars, countBar(years[i], n, things))
	}
	bars[len(bars)-1].Faint = unfinishedYear(data) != ""
	c := countChart(title, note+unfinishedYear(data), color, bars)
	c.Head = []string{"Year", "People"}
	return c
}
