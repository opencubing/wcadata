package web

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// firstChartYear is the first year with regular competitions. The only earlier
// one is the 1982 world championship.
const firstChartYear = 2003

// home is what the front page shows. It only depends on the snapshot.
type home struct {
	Facts  []fact
	Charts []*chart
}

type fact struct{ Value, Name string }

func buildHome(data *snapshot.Snapshot) (*home, error) {
	held := make([]bool, len(data.CompetitionDate))
	for _, c := range data.ResultCompetition {
		held[c] = true
	}
	competitions := 0
	for _, h := range held {
		if h {
			competitions++
		}
	}
	h := &home{Facts: []fact{
		{formatCount(len(data.PersonID)), "Competitors"},
		{formatCount(competitions), "Competitions"},
		{formatCount(len(data.ResultPerson)), "Results"},
	}}

	cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" })
	if cube < 0 || data.LastYear < firstChartYear {
		return h, nil
	}
	speed, err := speedChart(data, cube)
	if err != nil {
		return nil, err
	}
	averages, err := data.Ranking(cube, snapshot.Average, 0)
	if err != nil {
		return nil, err
	}
	h.Charts = append(h.Charts, speed)
	if len(averages.Result) > 0 {
		h.Charts = append(h.Charts, levelChart(data, averages, cube))
	}
	h.Charts = append(h.Charts, growthChart(data))
	return h, nil
}

// chartYears returns the first year that charts show, and the names of all.
func chartYears(data *snapshot.Snapshot) (first int, names []string) {
	first = max(firstChartYear, data.FirstYear)
	for y := first; y <= data.LastYear; y++ {
		names = append(names, strconv.Itoa(y))
	}
	return first, names
}

// labelYears writes every fifth year under a chart that has a band per year.
func labelYears(c *chart, first int) {
	for i, b := range c.Bands {
		if y := first + i; y%5 == 0 {
			c.Labels = append(c.Labels, label{b.Middle, chartHeight - 6, strconv.Itoa(y)})
		}
	}
}

// speedChart compares the fastest person of each year with the rest.
func speedChart(data *snapshot.Snapshot, event int) (*chart, error) {
	const place = 1000
	first, years := chartYears(data)
	fastest := series{"Fastest", make([]float64, len(years))}
	thousandth := series{formatCount(place) + "th", make([]float64, len(years))}
	median := series{"Median", make([]float64, len(years))}
	for i := range years {
		ranking, err := data.Ranking(event, snapshot.Single, first+i)
		if err != nil {
			return nil, err
		}
		// at returns the seconds of the person in a position, starting at 0.
		at := func(position int) float64 {
			entries, _ := data.Page(ranking, snapshot.Single, snapshot.Region{}, position, 1)
			if len(entries) == 0 {
				return 0
			}
			return float64(data.ResultSingle[entries[0].Result]) / 100
		}
		_, total := data.Page(ranking, snapshot.Single, snapshot.Region{}, 0, 0)
		fastest.values[i], median.values[i] = at(0), at(total/2)
		// With fewer people, this place says how many there were and not how fast.
		if total >= 2*place {
			thousandth.values[i] = at(place - 1)
		}
	}
	c := lineChart("Speed", "Best "+data.Events[event].Name+" single of each person in the year, in seconds. Lower is faster.", "blue",
		years, []series{fastest, thousandth, median}, func(v float64) string { return fmt.Sprintf("%.2f", v) })
	c.Head[0] = "Year"
	labelYears(c, first)
	return c, nil
}

// levelChart counts people by their best average.
func levelChart(data *snapshot.Snapshot, ranking snapshot.Ranking, event int) *chart {
	const (
		width = 5  // seconds in each column
		last  = 12 // the column that holds everything from a minute on
	)
	counts := make([]int, last+1)
	for i, result := range ranking.Result {
		if ranking.WorldBest(i) {
			counts[min(int(data.ResultAverage[result])/(width*100), last)]++
		}
	}
	names := make([]string, last+1)
	for i := range last {
		names[i] = fmt.Sprintf("%d to %d seconds", i*width, (i+1)*width)
	}
	names[last] = "1 minute or more"
	c := columnChart("Level", "People by their best "+data.Events[event].Name+" average, in groups of 5 seconds.", "orange", names, counts, "People")
	c.Head[0] = "Best average"
	c.Labels = append(c.Labels, label{c.Bands[last].Middle, chartHeight - 6, "60+"})
	for i := 0; i < last; i += 2 {
		c.Labels = append(c.Labels, label{c.Bands[i].X, chartHeight - 6, strconv.Itoa(i * width)})
	}
	return c
}

// growthChart counts the people who competed each year, in any event.
func growthChart(data *snapshot.Snapshot) *chart {
	first, years := chartYears(data)
	competed := make([]uint64, len(data.PersonID)) // a bit per year
	for i, p := range data.ResultPerson {
		y := int(data.CompetitionDate[data.ResultCompetition[i]]/10000) - first
		if y >= 0 {
			competed[p] |= 1 << y
		}
	}
	counts := make([]int, len(years))
	for _, bits := range competed {
		for y := range counts {
			counts[y] += int(bits >> y & 1)
		}
	}
	note := "People who competed each year, in any event."
	if last := data.LastYear; last == data.ExportDate.UTC().Year() {
		note += fmt.Sprintf(" %d is not over yet.", last)
	}
	c := columnChart("Growth", note, "green", years, counts, "People")
	c.Head[0] = "Year"
	labelYears(c, first)
	return c
}
