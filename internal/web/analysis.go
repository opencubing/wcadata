package web

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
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
	return localizedChart(func(l locale.Locale) *chart { return localCountryScatter(l, data, f, target) })
}

func localCountryScatter(l locale.Locale, data *snapshot.Snapshot, f *fastest, target *scatterTarget) *chart {
	unit := valueUnit(f.event, f.kind, f.countries[len(f.countries)-1].median)
	points := make([]scatterPoint, 0, len(f.countries))
	indexes := make([]int, 0, len(f.countries))
	for _, level := range f.countries {
		country := data.Countries[level.country]
		indexes = append(indexes, level.country)
		points = append(points, scatterPoint{
			name: l.Region(country.ISO2, country.Name),
			x:    float64(level.people),
			y:    level.median * unit.scale,
			text: l.Decimal(unit.format(level.median)),
			tip: []string{
				l.Text("%s people", l.Count(level.people)),
				l.Text("%s best", l.Decimal(unit.format(float64(level.fastest)))),
				l.Text("median of its best %d", f.group),
			},
			row: []string{
				locale.FormatCount(level.people),
				unit.format(level.median),
				unit.format(float64(level.fastest)),
				strconv.Itoa(f.group),
			},
			class: slug(data.Continents[data.Countries[level.country].Continent].Name),
			icon:  strings.ToLower(country.ISO2),
		})
	}
	c := localLogScatterChart(l,
		"Which countries have many fast people?",
		l.Text("Each point compares a country's number of competitors with a valid %s %s and the median result of its top %d, in %s. Equal steps across the horizontal axis represent tenfold increases.",
			eventInSentence(l, f.event), l.Text(kindName(f.kind)), f.group, l.Text(unit.name)),
		"mixed", "Competitors with a valid result", func(v float64) string { return l.Decimal(unit.axis(v)) }, points, target)
	c.ID, c.Name = "countries", "Countries"
	c.Head = l.Labels("Country", "People", "Median", "Best", "Group size")
	c.Legend = continentLegend(data, indexes)
	if target != nil {
		c.Title = "Which countries combine a large scene with a fast top 100?"
		c.Note += " " + l.Text("Faster times are higher. The shaded quadrant uses two reference cuts, not an overall ranking.")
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
	decorate := func(c *chart, l locale.Locale) {
		c.Dots[poland].Tag, c.Dots[canada].Tag = l.Region("PL", "Poland"), l.Region("CA", "Canada")
		c.Dots[poland].TagLeft = c.Dots[poland].X <= c.Dots[canada].X
		c.Dots[canada].TagLeft = !c.Dots[poland].TagLeft
		c.Observation = l.Text("Poland's top %d have a median of %s s, compared with %s s in Canada. Their pools of competitors with a valid average are %s and %s, respectively. This compares the top group, not the typical competitor.",
			f.group, l.Decimal(fmt.Sprintf("%.2f", pl.median/100)), l.Decimal(fmt.Sprintf("%.2f", ca.median/100)), l.Count(pl.people), l.Count(ca.people))
	}
	decorate(c, locale.Locale{Tag: "en"})
	if build := c.localized; build != nil {
		c.localized = func(l locale.Locale) *chart {
			local := build(l)
			decorate(local, l)
			return local
		}
	}
}

func logScatterChart(title, note, color, xName string, yAxis func(float64) string, points []scatterPoint, target *scatterTarget) *chart {
	return localLogScatterChart((locale.Locale{Tag: "en"}), title, note, color, xName, yAxis, points, target)
}

func localLogScatterChart(l locale.Locale, title, note, color, xName string, yAxis func(float64) string, points []scatterPoint, target *scatterTarget) *chart {
	const (
		height = 276
		left   = 64
		right  = analysisWidth - 32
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
	c.Wide, c.TipMain = true, 2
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
			grid.TextY, grid.Zero = grid.Y+4, false
		}
	}
	for p := lo; p <= hi; p++ {
		v := math.Pow(10, p)
		c.Labels = append(c.Labels, label{x(v), bottom + 16, l.CompactCount(int(v))})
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
