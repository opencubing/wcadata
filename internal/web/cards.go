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

// eventYears is like chartYears, from the first year of an event.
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

// minYearPeople is how many people a year needs to show how fast they were.
const minYearPeople = 10

// speedChart compares the best person of each year with the rest.
func speedChart(data *snapshot.Snapshot, event int) (*chart, error) {
	e := data.Events[event]
	first, years := eventYears(data, event)
	rankings, totals := make([]snapshot.Ranking, len(years)), make([]int, len(years))
	most := 0
	for i := range years {
		ranking, err := data.Ranking(event, snapshot.Single, first+i)
		if err != nil {
			return nil, err
		}
		rankings[i] = ranking
		_, totals[i] = data.Page(ranking, snapshot.Single, snapshot.Region{}, 0, 0)
		most = max(most, totals[i])
	}
	if most < minYearPeople {
		return nil, nil
	}
	// The first years of some events are the slow attempts of very few.
	for totals[0] < minYearPeople {
		first, years, rankings, totals = first+1, years[1:], rankings[1:], totals[1:]
	}
	// at returns the result of a year in a position that starts at 0.
	at := func(year, position int) float64 {
		entries, _ := data.Page(rankings[year], snapshot.Single, snapshot.Region{}, position, 1)
		if len(entries) == 0 {
			return 0
		}
		return float64(data.ResultSingle[entries[0].Result])
	}
	best := series{"Best", make([]float64, len(years))}
	if e.Format == "time" {
		best.name = "Fastest"
	}
	median := series{"Median", make([]float64, len(years))}
	slowest := 0.0
	for i := range years {
		if totals[i] < minYearPeople {
			continue
		}
		best.values[i], median.values[i] = at(i, 0), at(i, totals[i]/2)
		slowest = max(slowest, median.values[i])
	}
	all := []series{best}
	for _, place := range []int{1000, 100, 10} {
		if most < 2*place {
			continue
		}
		s := series{formatCount(place) + "th", make([]float64, len(years))}
		for i, total := range totals {
			// With fewer people, this place says how many there were and not how fast.
			if total >= 2*place {
				s.values[i] = at(i, place-1)
			}
		}
		all = append(all, s)
		break
	}
	all = append(all, median)
	s := scaleOf(e, snapshot.Single, slowest)
	for _, line := range all {
		for i, v := range line.values {
			if v != 0 {
				line.values[i] = s.value(v)
			}
		}
	}
	title, better := "Results", "Lower is better."
	switch e.Format {
	case "time":
		title, better = "Speed", "Lower is faster."
	case "multi":
		better = "Higher is better."
	}
	c := lineChart(title, fmt.Sprintf("Best %s single of each person in the year, in %s. %s", e.Name, s.name, better), "blue", years, all, s)
	c.Head[0] = "Year"
	labelYears(c, first)
	return c, nil
}

// levelWidths are the sizes of a group of results in the level chart. For times
// they are seconds.
var levelWidths = []float64{1, 2, 5, 10, 15, 20, 30, 60, 120, 300, 600, 1200}

// levelChart counts people by their best result.
func levelChart(data *snapshot.Snapshot, event int) (*chart, error) {
	const last = 12 // the column that holds everything from its start on
	e := data.Events[event]
	kind, err := usualKind(data, event)
	if err != nil {
		return nil, err
	}
	ranking, err := data.Ranking(event, kind, 0)
	if err != nil {
		return nil, err
	}
	var results []float64
	for i, result := range ranking.Result {
		if ranking.WorldBest(i) {
			results = append(results, float64(data.Values(kind)[result]))
		}
	}
	if len(results) == 0 {
		return nil, nil
	}
	s := scaleOf(e, kind, results[len(results)*4/5])
	for i, v := range results {
		results[i] = s.value(v)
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
	open := start+float64(columns)*width <= highest // the last column has no end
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
			// A long name under the last column moves to the left to fit.
			middle := min(plotLeft+x*(chartWidth-4-plotLeft)/float64(columns), chartWidth-float64(len(text))*capDigit/2)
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
	c := columnChart("Level", "People by their best "+e.Name+" "+kindName(kind)+groups+".", "orange", names, counts, "People")
	c.Head[0] = "Best " + kindName(kind)
	c.Labels = labels
	return c, nil
}

// peopleByYear returns a bit for each year in which each person had one of the
// results in a range. The lowest bit is the first year.
func peopleByYear(data *snapshot.Snapshot, from, to, first int) []uint64 {
	competed := make([]uint64, len(data.PersonID))
	for i := from; i < to; i++ {
		if y := int(data.CompetitionDate[data.ResultCompetition[i]]/10000) - first; y >= 0 {
			competed[data.ResultPerson[i]] |= 1 << y
		}
	}
	return competed
}

// addYears adds the years of a person to the counts of each year.
func addYears(counts []int, competed uint64) {
	for ; competed != 0; competed &= competed - 1 {
		counts[bits.TrailingZeros64(competed)]++
	}
}

// growthChart counts the people who competed in an event each year.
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
	c := columnChart("Growth", "People who competed in "+data.Events[event].Name+" each year."+unfinishedYear(data), "green", years, counts, "People")
	c.Head[0] = "Year"
	labelYears(c, first)
	return c
}

// labelYears writes every fifth year under a chart that has a band per year.
func labelYears(c *chart, first int) {
	for i, b := range c.Bands {
		if y := first + i; y%5 == 0 {
			c.Labels = append(c.Labels, label{b.Middle, chartHeight - 6, strconv.Itoa(y)})
		}
	}
}

// yearBars draws a bar for the number of things of each year.
func yearBars(title, note, color string, years []string, counts []int, things string) *chart {
	var bars []bar
	for i, n := range counts {
		bars = append(bars, countBar(years[i], n, things))
	}
	c := countChart(title, note, color, bars)
	c.Head = []string{"Year", "People"}
	return c
}
