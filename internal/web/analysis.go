package web

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const analysisWidth = 880

func fastestFor(countries []*fastest, event string, kind snapshot.Kind) *fastest {
	for _, f := range countries {
		if f.event.ID == event && f.kind == kind {
			return f
		}
	}
	return nil
}

type scatterPoint struct {
	name, text string
	x, y       float64
	tip, row   []string
	class      string
	icon       string
}

func countryScatter(data *snapshot.Snapshot, f *fastest) *chart {
	if f == nil || len(f.countries) < 2 {
		return nil
	}
	unit := valueUnit(f.event, f.kind, f.countries[len(f.countries)-1].median)
	points := make([]scatterPoint, 0, len(f.countries))
	indexes := make([]int, 0, len(f.countries))
	for _, level := range f.countries {
		country := data.Countries[level.country]
		indexes = append(indexes, level.country)
		points = append(points, scatterPoint{
			name: country.Name,
			x:    float64(level.people),
			y:    level.median * unit.scale,
			text: unit.format(level.median),
			tip: []string{
				formatCount(level.people) + " people",
				unit.format(float64(level.fastest)) + " best",
				"median of its best " + strconv.Itoa(f.group),
			},
			row: []string{
				formatCount(level.people),
				unit.format(level.median),
				unit.format(float64(level.fastest)),
				strconv.Itoa(f.group),
			},
			class: slug(data.Continents[data.Countries[level.country].Continent].Name),
			icon:  strings.ToLower(country.ISO2),
		})
	}
	c := logScatterChart(
		"Which countries have many fast people?",
		fmt.Sprintf("Each point compares a country's number of competitors with a valid %s %s and the median result of its top %d, in %s. Equal steps across the horizontal axis represent tenfold increases.",
			f.event.Name, kindName(f.kind), f.group, unit.name),
		"mixed", "People", unit.axis, points)
	c.ID, c.Name = "countries", "Countries"
	c.Head = []string{"Country", "People", "Median", "Best", "Group size"}
	c.Legend = continentLegend(data, indexes)
	return c
}

func logScatterChart(title, note, color, xName string, yAxis func(float64) string, points []scatterPoint) *chart {
	const (
		height = 276
		left   = 64
		right  = analysisWidth - 18
		top    = 24
		bottom = height - 48
	)
	minX, maxX, highest := points[0].x, points[0].x, 0.0
	for _, p := range points {
		minX, maxX = min(minX, p.x), max(maxX, p.x)
		highest = max(highest, p.y)
	}
	step := axisStep(highest)
	c := newSizedChart(title, note, color, analysisWidth, height, left, right, top, bottom, highest, step, 1, yAxis)
	c.Bands = c.Bands[:0]
	c.Wide = true
	c.XName = xName
	lo, hi := math.Floor(math.Log10(minX)), math.Ceil(math.Log10(maxX))
	if hi == lo {
		hi = lo + 1
	}
	x := func(v float64) float64 {
		return round(left + (math.Log10(v)-lo)/(hi-lo)*(right-left))
	}
	for p := lo; p <= hi; p++ {
		v := math.Pow(10, p)
		c.Labels = append(c.Labels, label{x(v), bottom + 16, compact(int(v))})
	}
	for i, p := range points {
		x, y := x(p.x), c.y(p.y, axisTop(highest, step))
		c.Dots = append(c.Dots, dot{X: x, Y: y, R: 6, Class: p.class, Icon: p.icon, Text: p.name + ": " + p.text})
		// The hit area is the visible size of the dot, so that neighbors do not steal its hover.
		c.Bands = append(c.Bands, band{X: x - 8, Width: 16, Middle: x, HitY: y - 8, HitHeight: 16, LinkIcon: p.icon, Text: p.name + ": " + p.text, Color: p.class})
		c.setTip(i, y-10, 8, append([]string{p.name, p.text}, p.tip...)...)
		c.Rows = append(c.Rows, append([]string{p.name}, p.row...))
	}
	return c
}
