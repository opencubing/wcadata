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

type scatterTarget struct {
	minPeople, maxSeconds float64
	label                 string
}

func countryScatter(data *snapshot.Snapshot, f *fastest, target *scatterTarget) *chart {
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
		"mixed", "Competitors with a valid result", unit.axis, points, target)
	c.ID, c.Name = "countries", "Countries"
	c.Head = []string{"Country", "People", "Median", "Best", "Group size"}
	c.Legend = continentLegend(data, indexes)
	if target != nil {
		c.Title = "Which countries combine a large scene with a fast top 100?"
		c.Note += " Faster times are higher. The shaded quadrant uses two reference cuts, not an overall ranking."
	}
	return c
}

func highlightCountryDepth(data *snapshot.Snapshot, f *fastest, c *chart) {
	poland, canada := -1, -1
	for i, level := range f.countries {
		switch data.Countries[level.country].ISO2 {
		case "PL":
			poland = i
		case "CA":
			canada = i
		}
	}
	if poland < 0 || canada < 0 {
		return
	}
	pl, ca := f.countries[poland], f.countries[canada]
	c.Dots[poland].Tag, c.Dots[canada].Tag = "Poland", "Canada"
	c.Dots[poland].TagLeft = c.Dots[poland].X <= c.Dots[canada].X
	c.Dots[canada].TagLeft = !c.Dots[poland].TagLeft
	c.Observation = fmt.Sprintf("Poland's top %d have a median of %.2f s, compared with %.2f s in Canada. Their pools of competitors with a valid average are %s and %s, respectively. This compares the top group, not the typical competitor.",
		f.group, pl.median/100, ca.median/100, formatCount(pl.people), formatCount(ca.people))
}

func logScatterChart(title, note, color, xName string, yAxis func(float64) string, points []scatterPoint, target *scatterTarget) *chart {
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
	if target != nil {
		minX, maxX = min(minX, target.minPeople/2), max(maxX, target.minPeople*2)
		highest = max(highest, target.maxSeconds*2)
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
	y := func(v float64) float64 {
		pos := c.y(v, axisTop(highest, step))
		if target != nil {
			return round(c.Top + c.Bottom - pos)
		}
		return pos
	}
	if target != nil {
		c.Quadrant = &quadrant{X: x(target.minPeople), Y: y(target.maxSeconds), Label: target.label}
		for i := range c.Grid {
			grid := &c.Grid[i]
			grid.Y = round(c.Top + c.Bottom - grid.Y)
			grid.TextY = grid.Y + 4
		}
	}
	for p := lo; p <= hi; p++ {
		v := math.Pow(10, p)
		c.Labels = append(c.Labels, label{x(v), bottom + 16, compact(int(v))})
	}
	for i, p := range points {
		x, y := x(p.x), y(p.y)
		c.Dots = append(c.Dots, dot{X: x, Y: y, R: 6, Class: p.class})
		// The hit area is the visible size of the dot, so that neighbors do not steal its hover.
		c.Bands = append(c.Bands, band{X: x - 8, Width: 16, Middle: x, HitY: y - 8, HitHeight: 16, LinkIcon: p.icon, Text: strings.Join(append([]string{p.name, p.text}, p.tip...), ", "), Color: p.class})
		c.setTip(i, y-10, 8, append([]string{p.name, p.text}, p.tip...)...)
		c.Rows = append(c.Rows, append([]string{p.name}, p.row...))
	}
	return c
}
