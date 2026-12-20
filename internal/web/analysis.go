package web

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const analysisWidth = 880

func buildHomeAnalysis(data *snapshot.Snapshot, event int, countries []*fastest) ([]*chart, error) {
	var charts []*chart
	first, years, all, s, err := speedData(data, event)
	if err != nil {
		return nil, err
	}
	if len(all) > 0 {
		c := stepChart("How did speed change?", speedNote(data.Events[event], s), "blue", years, all, s, analysisWidth)
		c.ID, c.Name, c.XName, c.Wide = "speed", "Speed", "Year", true
		c.Head[0] = "Year"
		labelYears(c, first)
		charts = append(charts, c)
	}

	kind, err := usualKind(data, event)
	if err != nil {
		return nil, err
	}
	if c := countryScatter(data, fastestFor(countries, data.Events[event].ID, kind)); c != nil {
		charts = append(charts, c)
	}
	if c := practice(data, event); c != nil {
		c.ID, c.Name = "practice", "Practice"
		charts = append(charts, c)
	}
	if c := slowerFinals(data, event); c != nil {
		c.ID, c.Name, c.Color = "finals", "Finals", "orange"
		charts = append(charts, c)
	}
	return charts, nil
}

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
	fill, icon string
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
			fill: continentFill(data, level.country),
			icon: strings.ToLower(country.ISO2),
		})
	}
	c := logScatterChart(
		"Which countries have many fast people?",
		fmt.Sprintf("Each point is a country: people with a %s %s, and the median of its %d best, in %s. Lower is faster.",
			f.event.Name, kindName(f.kind), f.group, unit.name),
		"mixed", "People", unit.axis, points)
	c.ID, c.Name = "countries", "Countries"
	c.Head = []string{"Country", "People", "Median", "Best", "Group size"}
	c.Legend = continentLegend(data, indexes)
	return c
}

func logScatterChart(title, note, color, xName string, yAxis func(float64) string, points []scatterPoint) *chart {
	const (
		height = 360
		left   = 64
		right  = analysisWidth - 18
		top    = 24
		bottom = 300
	)
	minX, maxX, highest := points[0].x, points[0].x, 0.0
	widest := 0
	for _, p := range points {
		minX, maxX = min(minX, p.x), max(maxX, p.x)
		highest = max(highest, p.y)
		widest = max(widest, len([]rune(p.name)))
	}
	step := axisStep(highest)
	c := newSizedChart(title, note, color, analysisWidth, height, left, right, top, bottom, highest, step, 1, yAxis)
	c.Bands = c.Bands[:0]
	c.Wide = true
	c.TipWidth = max(180, 24+barTipLetter*widest)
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
		c.Dots = append(c.Dots, dot{X: x, Y: y, R: 6, Fill: p.fill, Icon: p.icon, Text: p.name + ": " + p.text})
		c.Bands = append(c.Bands, band{X: x - 12, Width: 24, Middle: x, HitY: y - 12, HitHeight: 24, LinkIcon: p.icon, Text: p.name + ": " + p.text})
		c.setScatterTip(i, p, y)
		c.Rows = append(c.Rows, append([]string{p.name}, p.row...))
	}
	return c
}

func (c *chart) setScatterTip(i int, p scatterPoint, y float64) {
	const nameLine, valueLine, firstLine = 22, 46, 66
	t := &c.Bands[i]
	t.TipHeight = float64(firstLine + (len(p.tip)-1)*tooltipLine + 10)
	t.TipY = round(max(c.Top, min(y-10, c.Bottom-t.TipHeight)))
	t.TipX = t.Middle + 16
	if t.Middle > float64(c.Width)/2 {
		t.TipX = t.Middle - 16 - float64(c.TipWidth)
	}
	t.TipX = round(t.TipX)
	x := t.TipX + 12
	t.Tip = []label{{x, t.TipY + nameLine, p.name}, {x, t.TipY + valueLine, p.text}}
	for j, text := range p.tip {
		t.Tip = append(t.Tip, label{x, t.TipY + float64(firstLine+j*tooltipLine), text})
	}
}

func continentFill(data *snapshot.Snapshot, country int) string {
	switch slug(data.Continents[data.Countries[country].Continent].Name) {
	case "europe":
		return "#257de0"
	case "asia":
		return "#e0a400"
	case "africa":
		return "#222"
	case "oceania":
		return "#12946b"
	case "south-america":
		return "#f080a8"
	default:
		return "#d6263f"
	}
}
