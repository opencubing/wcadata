package web

import (
	"fmt"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type recordMark struct {
	date  uint32
	value float64
}

func recordHistory(data *snapshot.Snapshot, event int) *chart {
	e := data.Events[event]
	if e.Format == "multi" {
		return nil
	}
	from, to := data.EventResults(event)
	var marks [2][]recordMark
	var best [2]int32
	var firstDate, lastDate uint32
	for i := from; i < to; i++ {
		date := data.CompetitionDate[data.ResultCompetition[i]]
		for k, v := range [2]int32{data.ResultSingle[i], data.ResultAverage[i]} {
			if v <= 0 {
				continue
			}
			if firstDate == 0 {
				firstDate = date
			}
			lastDate = date
			if best[k] > 0 && v >= best[k] {
				continue
			}
			best[k] = v
			n := len(marks[k])
			if n > 0 && marks[k][n-1].date == date {
				marks[k][n-1].value = float64(v)
			} else {
				marks[k] = append(marks[k], recordMark{date, float64(v)})
			}
		}
	}
	if firstDate == lastDate {
		return nil
	}
	first := int(firstDate / 10000)
	years := yearNames(first, data.LastYear-first+1)
	slowest := 0.0
	var all []series
	var paths [][]recordMark
	for k, changes := range marks {
		if len(changes) == 0 {
			continue
		}
		name := "Single"
		if k == int(snapshot.Average) {
			name = "Average"
		}
		s := newSeries(name, len(years))
		for i := range changes {
			if e.Format == "time" || k == int(snapshot.Average) {
				changes[i].value /= 100
			}
		}
		for y, i := 0, 0; y < len(years); y++ {
			for i < len(changes) && int(changes[i].date/10000) <= first+y {
				i++
			}
			if i > 0 {
				s.values[y] = changes[i-1].value
			}
		}
		slowest = max(slowest, changes[0].value)
		paths, all = append(paths, changes), append(all, s)
	}
	unit, direction := "seconds", "Lower is faster."
	if e.Format == "number" {
		unit, direction = "moves", "Fewer is better."
	}
	text := func(v float64) string { return fmt.Sprintf("%.2f", v) }
	axis := func(v float64) string { return compact(int(v)) }
	step := max(1, axisStep(slowest))
	s := scale{text: text, axis: axis, step: func(float64) float64 { return step }}
	note := fmt.Sprintf("Each step marks a new %s world record on its competition date, in %s. %s The CSV reports the record at each year-end.", e.Name, unit, direction)
	c := stepChart("How far has the world record fallen?", note+unfinishedYear(data), "blue", years, all, s, analysisWidth)
	top := axisTop(slowest, step)
	// The first record can be slower than any of the annual values.
	c.Grid = nil
	for v := 0.0; v <= top; v += step {
		y := c.y(v, top)
		c.Grid = append(c.Grid, gridLine{Y: y, TextY: y + 4, Text: axis(v)})
	}
	for j, changes := range paths {
		var path strings.Builder
		for i, m := range changes {
			x := recordX(c, first, len(years), m.date)
			y := c.y(m.value, top)
			if i == 0 {
				fmt.Fprintf(&path, "M%g %g", x, y)
			} else {
				fmt.Fprintf(&path, "H%gV%g", x, y)
			}
		}
		end := c.Right
		if unfinishedYear(data) != "" {
			y, m, d := data.ExportDate.UTC().Date()
			end = recordX(c, first, len(years), uint32(y*10000+int(m)*100+d))
		}
		l := &c.Lines[j]
		l.X, l.Y = end, c.y(changes[len(changes)-1].value, top)
		l.LabelX, l.LabelY = end+9, l.Y
		fmt.Fprintf(&path, "H%g", end)
		l.Path = path.String()
	}
	for i := range c.Bands {
		b := &c.Bands[i]
		b.MarkerX = min(c.Right, b.X+b.Width)
		if i == len(years)-1 {
			b.MarkerX = c.Lines[0].X
		}
		for j := range b.Points {
			p := &b.Points[j]
			p.Y = c.y(all[p.Line].values[i], top)
		}
	}
	c.spreadLabels()
	setWideYears(c, first)
	c.ID, c.Name = "record", "World record"
	c.More = &link{Path: "https://www.worldcubeassociation.org/results/records?event_id=" + e.ID, Text: "See official records"}
	return c
}

func recordX(c *chart, first, years int, date uint32) float64 {
	y := int(date / 10000)
	start := time.Date(y, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(1, 0, 0)
	day := time.Date(y, time.Month(date/100%100), int(date%100), 0, 0, 0, 0, time.UTC)
	part := float64(day.Sub(start)) / float64(end.Sub(start))
	return round(c.Left + (float64(y-first)+part)*(c.Right-c.Left)/float64(years))
}
