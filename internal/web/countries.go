package web

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	maxBars         = 20
	enoughCountries = 10
)

// Events with few competitors need a smaller group.
var groupSizes = []int{100, 50, 25, 10}

var shortNames = map[string]string{
	"222": "2x2", "333": "3x3", "444": "4x4", "555": "5x5", "666": "6x6", "777": "7x7",
	"333bf": "3BLD", "444bf": "4BLD", "555bf": "5BLD", "333mbf": "MBLD", "333fm": "FMC", "333oh": "OH",
	"clock": "Clock", "minx": "Mega", "pyram": "Pyra", "skewb": "Skewb", "sq1": "SQ-1", "fto": "FTO",
	"333ft": "Feet", "magic": "Magic", "mmagic": "M. Magic",
}

type fastest struct {
	Path    string
	Event   string
	Events  []link
	Kinds   []link
	Chart   *chart
	Scatter *chart

	event     snapshot.Event
	kind      snapshot.Kind
	group     int
	countries []countryLevel
}

type link struct {
	Path, Text, Title string
	Icon              string
	Current           bool
}

// In the units of the export.
type countryLevel struct {
	country       int
	median        float64
	fastest, last int32
	people        int
}

func compareCountries(data *snapshot.Snapshot, ranking snapshot.Ranking, kind snapshot.Kind, enough int, include func(snapshot.Country) bool) (group int, countries []countryLevel) {
	values := data.Values(kind)
	best := make([][]int32, len(data.Countries))
	people := make([]int, len(data.Countries))
	for i, result := range ranking.Result {
		c := ranking.Country(i)
		people[c]++
		if len(best[c]) < groupSizes[0] {
			best[c] = append(best[c], values[result])
		}
	}
	for _, group = range groupSizes {
		countries = countries[:0]
		for c, v := range best {
			if len(v) < group || !include(data.Countries[c]) {
				continue
			}
			countries = append(countries, countryLevel{
				country: c,
				median:  float64(v[(group-1)/2]+v[group/2]) / 2,
				fastest: v[0], last: v[group-1],
				people: people[c],
			})
		}
		if len(countries) >= enough {
			break
		}
	}
	if len(countries) < 2 {
		return 0, nil
	}
	slices.SortFunc(countries, func(a, b countryLevel) int {
		return cmp.Or(cmp.Compare(a.median, b.median), cmp.Compare(data.Countries[a.country].Name, data.Countries[b.country].Name))
	})
	return group, countries
}

func buildFastest(data *snapshot.Snapshot) ([]*fastest, error) {
	var pages []*fastest
	for i, e := range data.Events {
		// A multi-blind result is not an amount, so it has no median.
		if e.Format == "multi" {
			continue
		}
		for _, kind := range []snapshot.Kind{snapshot.Single, snapshot.Average} {
			ranking, err := data.Ranking(i, kind, 0)
			if err != nil {
				return nil, err
			}
			group, countries := compareCountries(data, ranking, kind, enoughCountries, func(snapshot.Country) bool { return true })
			if len(countries) == 0 {
				continue
			}
			p := &fastest{Event: e.Name, event: e, kind: kind, group: group, countries: countries}
			p.Path = "/countries/fastest/" + e.ID + "/" + kindName(kind)
			p.Chart = p.draw(data)
			pages = append(pages, p)
		}
	}
	for _, p := range pages {
		p.link(pages)
	}
	return pages, nil
}

func (p *fastest) link(pages []*fastest) {
	for _, to := range pages {
		if to.event.ID == p.event.ID {
			text := "Single"
			if to.kind == snapshot.Average {
				text = "Average"
			}
			p.Kinds = append(p.Kinds, link{Path: to.Path, Text: text, Current: to == p})
		}
		l := link{Path: to.Path, Text: cmp.Or(shortNames[to.event.ID], to.Event), Title: to.Event, Current: to.event.ID == p.event.ID}
		if n := len(p.Events); n > 0 && p.Events[n-1].Title == to.Event {
			if to.kind == p.kind {
				p.Events[n-1] = l
			}
		} else {
			p.Events = append(p.Events, l)
		}
	}
}

func kindName(kind snapshot.Kind) string {
	if kind == snapshot.Average {
		return "average"
	}
	return "single"
}

func (p *fastest) draw(data *snapshot.Snapshot) *chart {
	return localizedChart(func(l locale.Locale) *chart { return p.localizedBars(data, l) })
}

func (p *fastest) localizedBars(data *snapshot.Snapshot, l locale.Locale) *chart {
	countries := p.countries[:min(len(p.countries), maxBars)]
	unit := valueUnit(p.event, p.kind, countries[len(countries)-1].median)
	var bars []bar
	var indexes []int
	for _, c := range countries {
		country := data.Countries[c.country]
		indexes = append(indexes, c.country)
		bars = append(bars, inCountry(data, c.country, bar{
			Name:  l.Region(country.ISO2, country.Name),
			Value: c.median * unit.scale,
			Text:  l.Decimal(unit.format(c.median)),
			Tip: []string{
				l.Text("median of its best %d", p.group),
				l.Text("%s best", l.Decimal(unit.format(float64(c.fastest)))),
				l.Text("%s number %d", l.Decimal(unit.format(float64(c.last))), p.group),
				l.Text("%s people", l.Count(c.people)),
			},
			Row: []string{unit.format(float64(c.fastest)), unit.format(float64(c.last)), locale.FormatCount(c.people)},
		}))
	}
	highest := bars[len(bars)-1].Value
	c := barChart("Fastest countries",
		l.Text("Compare the median %s result among each country's top %d competitors in %s. Results are in %s; lower is better.",
			l.Text(kindName(p.kind)), p.group, eventInSentence(l, p.event), l.Text(unit.name)),
		bars, unit.step(highest))
	c.ID = "fastest"
	c.Name = "Fastest countries"
	c.Head = []string{l.Text("Country"), l.Text("Median"), l.Text("Best"), l.Text("Number %d", p.group), l.Text("People")}
	for i, country := range countries {
		c.Rows[i][1] = unit.format(country.median)
	}
	c.Legend = continentLegend(data, indexes)
	return c
}

type unit struct {
	name   string
	scale  float64              // turns a value of the export into the axis unit
	format func(float64) string // takes a value of the export
	axis   func(float64) string // takes a value of the axis
	step   func(float64) float64
}

func valueUnit(e snapshot.Event, kind snapshot.Kind, highest float64) unit {
	whole := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	switch {
	case e.Format == "number" && kind == snapshot.Average: // moves times 100
		return unit{"moves", 0.01, func(v float64) string { return fmt.Sprintf("%.2f", math.Round(v)/100) }, whole, axisStep}
	case e.Format == "number":
		return unit{"moves", 1, whole, whole, axisStep}
	case highest < 60_00: // centiseconds
		return unit{"seconds", 0.01, func(v float64) string { return fmt.Sprintf("%.2f", math.Round(v)/100) }, whole, axisStep}
	}
	return unit{"minutes and seconds", 0.01,
		func(v float64) string { return clock(v / 100) }, clock,
		clockStep}
}

func clockStep(highest float64) float64 {
	for _, step := range []float64{15, 30, 60, 120, 300, 600, 1200} {
		if highest <= 5*step {
			return step
		}
	}
	return 3600
}

func clock(seconds float64) string {
	s := int(math.Round(seconds))
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func slug(name string) string { return strings.ReplaceAll(strings.ToLower(name), " ", "-") }
