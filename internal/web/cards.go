package web

import (
	"fmt"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"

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
	c := lineChart(speedTitle(data.Events[event]), speedNote(data.Events[event], s)+unfinishedYear(data), "blue", years, all, s)
	c.ID = "speed"
	c.Head[0] = "Year"
	labelYears(c, first)
	return c, nil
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

func speedNote(e snapshot.Event, s scale) string {
	better := "Lower is better."
	if e.Format == "time" {
		better = "Lower is faster."
	} else if e.Format == "multi" {
		better = "Higher is better."
	}
	return fmt.Sprintf("Compare the leading and median %s singles each year, in %s. Each competitor contributes their best single. %s", e.Name, s.name, better)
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
		s := newSeries(formatCount(place)+"th", len(years))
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
	c := lineChart(speedTitle(e), speedNote(e, s), "blue", years, all, s)
	c.ID = "speed"
	c.Head[0] = "Year"
	labelYears(c, first)
	return c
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
	names := make([]string, columns)
	var labels []label
	for i := range names {
		from := start + float64(i)*width
		to, x := from+width, float64(i)
		if whole {
			to, x = to-1, x+0.5
		}
		text := s.axis(from)
		switch {
		case open && i == columns-1:
			names[i] = text + s.suffix() + " or more"
			text, x = text+"+", float64(i)+0.5
		case from == to:
			names[i] = text + s.suffix()
			if from == 1 {
				names[i] = strings.TrimSuffix(names[i], "s")
			}
		default:
			names[i] = text + " to " + s.axis(to) + s.suffix()
		}
		if i%2 == 0 {
			const axisCharWidth = 8
			middle := columnInset + x*(chartWidth-2*columnInset)/float64(columns)
			halfWidth := float64(len(text)) * axisCharWidth / 2
			middle = min(chartWidth-halfWidth, max(halfWidth, middle))
			labels = append(labels, label{round(middle), chartHeight - 6, text})
		}
	}

	groups := ", in " + s.name
	switch {
	case s.minutes && width > 60:
		groups = fmt.Sprintf(", in groups of %g minutes", width/60)
	case s.minutes:
		groups = fmt.Sprintf(", in groups of %g seconds", width)
	case width > 1:
		groups = fmt.Sprintf(", in groups of %g %s", width, s.name)
	}
	c := columnChart("Level", fmt.Sprintf("Distribution of competitors by their all-time best %s %s%s. Each person is counted once.", e.Name, kindName(kind), groups), "orange", names, counts, "People")
	c.ID = "level"
	c.Head[0] = "Best " + kindName(kind)
	c.Labels = labels
	return c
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
	return growthColumns(data, fmt.Sprintf("Annual participation in %s. Each person counts once per year, even if they did not record a valid result.", data.Events[event].Name), first, counts)
}

func growthColumns(data *snapshot.Snapshot, note string, first int, counts []int) *chart {
	c := columnChart("Growth", note+unfinishedYear(data), "green", yearNames(first, len(counts)), counts, "People")
	c.ID = "growth"
	c.Columns[len(c.Columns)-1].Faint = unfinishedYear(data) != ""
	c.Head[0] = "Year"
	labelYears(c, first)
	return c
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
