package analysis

import (
	"fmt"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type recordMark struct {
	date  uint32
	value float64
}

func recordHistory(data *snapshot.Snapshot, event int) *chart.Chart {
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
	var all []chart.Series
	var paths [][]recordMark
	for k, changes := range marks {
		if len(changes) == 0 {
			continue
		}
		name := "Single"
		if k == int(snapshot.Average) {
			name = "Average"
		}
		s := chart.NewSeries(name, len(years))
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
				s.Values[y] = changes[i-1].value
			}
		}
		slowest = max(slowest, changes[0].value)
		paths, all = append(paths, changes), append(all, s)
	}
	unfinished, exportDate := unfinishedYear(data) != "", data.ExportDate.UTC()
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		return recordChart(e, first, years, all, paths, slowest, unfinished, exportDate, l)
	})
}

func recordChart(e snapshot.Event, first int, years []string, all []chart.Series, paths [][]recordMark, slowest float64, unfinished bool, exportDate time.Time, loc locale.Locale) *chart.Chart {
	unit, direction := "seconds", "Lower is faster."
	if e.Format == "number" {
		unit, direction = "moves", "Fewer is better."
	}
	text := func(v float64) string { return fmt.Sprintf("%.2f", v) }
	axis := func(v float64) string { return loc.CompactCount(int(v)) }
	step := max(1, chart.AxisStep(slowest))
	s := chart.Scale{Text: func(v float64) string { return loc.Decimal(text(v)) }, Axis: axis, Step: func(float64) float64 { return step }}
	note := loc.Text("Each step marks a new %s world record on its competition date, in %s. %s The CSV reports the record at each year-end.",
		EventInSentence(loc, e), loc.Text(unit), loc.Text(direction))
	if unfinished {
		note += " " + loc.Text("%d data are year to date.", exportDate.Year())
	}
	c := chart.Steps("How far has the world record fallen?", note, "blue", years, chart.LocalSeries(loc, all), s, chart.WideWidth)
	top := chart.AxisTop(slowest, step)
	// The first record can be slower than any of the annual values.
	c.Grid = nil
	for v := 0.0; v <= top; v += step {
		y := c.Y(v, top)
		c.Grid = append(c.Grid, chart.GridLine{Y: y, TextY: y + 4, Text: axis(v), Zero: v == 0})
	}
	for j, changes := range paths {
		var path strings.Builder
		for i, m := range changes {
			x := recordX(c, first, len(years), m.date)
			y := c.Y(m.value, top)
			if i == 0 {
				fmt.Fprintf(&path, "M%g %g", x, y)
			} else {
				fmt.Fprintf(&path, "H%gV%g", x, y)
			}
		}
		end := c.Right
		if unfinished {
			y, m, d := exportDate.Date()
			end = recordX(c, first, len(years), uint32(y*10000+int(m)*100+d))
		}
		l := &c.Lines[j]
		l.X, l.Y = end, c.Y(changes[len(changes)-1].value, top)
		l.LabelX, l.LabelY = end+chart.LineLabelGap, l.Y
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
			p.Y = c.Y(all[p.Line].Values[i], top)
		}
	}
	c.SpreadLabels()
	c.LocalizeWideYears(first, loc)
	c.SetSeriesRows(all, text)
	c.ID, c.Name = "record", "World record"
	c.More = &chart.Link{Path: "https://www.worldcubeassociation.org/results/records?event_id=" + e.ID, Text: "See official records"}
	return c
}

func recordX(c *chart.Chart, first, years int, date uint32) float64 {
	y := int(date / 10000)
	start := time.Date(y, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(1, 0, 0)
	day := time.Date(y, time.Month(date/100%100), int(date%100), 0, 0, 0, 0, time.UTC)
	part := float64(day.Sub(start)) / float64(end.Sub(start))
	return chart.Round(c.Left + (float64(y-first)+part)*(c.Right-c.Left)/float64(years))
}
