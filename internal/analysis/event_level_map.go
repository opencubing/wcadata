package analysis

import (
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Seconds, for 3x3x3.
var levelMapLimits = []int{8, 10, 12, 15, 20, 25, 30, 40}

func levelInOtherEvents(data *snapshot.Snapshot, cube int, uses []eventUse) (*chart.Chart, error) {
	best := func(event int) (map[uint32]int32, error) {
		ranking, err := data.Ranking(event, snapshot.Average, 0)
		if err != nil {
			return nil, err
		}
		averages := make(map[uint32]int32, len(ranking.Result))
		for i, r := range ranking.Result {
			if ranking.WorldBest(i) {
				averages[data.ResultPerson[r]] = data.ResultAverage[r]
			}
		}
		return averages, nil
	}
	level, err := best(cube)
	if err != nil {
		return nil, err
	}
	people := make([]int, len(levelMapLimits)+1)
	bandOf := func(average int32) int { return groupOf(average, levelMapLimits) }
	for _, average := range level {
		people[bandOf(average)]++
	}
	type cell struct {
		people int
		median float64
	}
	type column struct {
		event snapshot.Event
		cells []cell
	}
	var columns []column
	for i, e := range data.Events {
		if i == cube || e.Format != "time" || uses[i].recent == 0 {
			continue
		}
		averages, err := best(i)
		if err != nil {
			return nil, err
		}
		groups := make([][]int32, len(people))
		for p, average := range averages {
			if own := level[p]; own > 0 {
				groups[bandOf(own)] = append(groups[bandOf(own)], average)
			}
		}
		col, enough := column{e, make([]cell, len(people))}, false
		for j, g := range groups {
			col.cells[j].people = len(g)
			if len(g) >= minSample {
				slices.Sort(g)
				col.cells[j].median = middleResult(g) / 100
				enough = true
			}
		}
		if enough {
			columns = append(columns, col)
		}
	}
	var bands []int
	for i := range people {
		if slices.ContainsFunc(columns, func(c column) bool { return c.cells[i].median > 0 }) {
			bands = append(bands, i)
		}
	}
	if len(bands) < 2 {
		return nil, nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		c := &chart.Chart{Title: "What is your 3x3 level worth in other events?", Color: "orange", Wide: true,
			Note: l.Text("Find your best 3x3 average on the left and read across: each cell is the median best average of the people at that level, in seconds or minutes. The darker the cell, the more of them have an average in that event, so a pale one describes a few specialists. Cells with fewer than %d people are empty.", minSample),
			Head: l.Labels("Best 3x3 average")}
		for _, col := range columns {
			name := l.Text(ShortEvent(col.event))
			c.Head = append(c.Head, name, name+" ("+l.Text("people")+")")
			c.HeatHeaders = append(c.HeatHeaders, chart.HeatHeading{Name: name, Icon: col.event.ID})
		}
		c.Head = append(c.Head, l.Text("People in row"))
		for _, i := range bands {
			row := []string{secondsGroup(l, levelMapLimits, i)}
			var cells []chart.HeatCell
			for _, col := range columns {
				in := col.cells[i]
				if in.median == 0 {
					row = append(row, "none", locale.FormatCount(in.people))
					cells = append(cells, chart.HeatCell{Detail: l.Text("Not enough data"), Tone: chart.NoTone})
					continue
				}
				share := 100 * float64(in.people) / float64(people[i])
				row = append(row, chart.TimeText(in.median), locale.FormatCount(in.people))
				cells = append(cells, chart.HeatCell{Text: l.Decimal(chart.TimeText(in.median)),
					Detail: l.Text("%s of %s people", l.Count(in.people), l.Count(people[i])) + " (" + l.Percentage(share, in.people) + ")", Tone: min(4, int(share/20))})
			}
			c.Heat = append(c.Heat, cells)
			c.Rows = append(c.Rows, append(row, locale.FormatCount(people[i])))
		}
		return c
	}), nil
}

// groupOf expects centiseconds and limits in seconds. A result on a limit is not under it.
func groupOf(average int32, limits []int) int {
	i := 0
	for i < len(limits) && int(average) >= 100*limits[i] {
		i++
	}
	return i
}

func secondsGroup(l locale.Locale, limits []int, i int) string {
	switch i {
	case 0:
		return l.Text("Under %s", strconv.Itoa(limits[0])+" s")
	case len(limits):
		return l.Text("%s or more", strconv.Itoa(limits[i-1])+" s")
	}
	return l.Text("%s to %s", strconv.Itoa(limits[i-1]), strconv.Itoa(limits[i])+" s")
}
