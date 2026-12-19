package web

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	// maxBars is how many countries or people a chart compares.
	maxBars = 20
	// enoughCountries is how many must have a group of people to compare groups
	// of that size.
	enoughCountries = 10
)

// groupSizes are how many people stand for each country. Events with few
// competitors need a smaller group.
var groupSizes = []int{100, 50, 25, 10}

// shortNames are the usual abbreviations of the events. An event that is not
// here shows its full name.
var shortNames = map[string]string{
	"222": "2x2", "333": "3x3", "444": "4x4", "555": "5x5", "666": "6x6", "777": "7x7",
	"333bf": "3BLD", "444bf": "4BLD", "555bf": "5BLD", "333fm": "FMC", "333oh": "OH",
	"clock": "Clock", "minx": "Mega", "pyram": "Pyra", "skewb": "Skewb", "sq1": "SQ-1", "fto": "FTO",
	"333ft": "Feet", "magic": "Magic", "mmagic": "M. Magic",
}

// strongest is the comparison of countries for one event and kind of result.
type strongest struct {
	Path   string
	Event  string
	Events []link
	Kinds  []link
	Chart  *chart

	event     snapshot.Event
	kind      snapshot.Kind
	group     int
	countries []countryLevel
}

type link struct {
	Path, Text, Title string
	Current           bool
}

// countryLevel describes the best people of a country, in the units of the
// export.
type countryLevel struct {
	country       int
	median        float64 // of the group
	fastest, last int32   // first and last of the group
	people        int     // all who have a result
}

// compareCountries orders countries by the median of their best people. It
// returns none if there is too little to compare.
func compareCountries(data *snapshot.Snapshot, ranking snapshot.Ranking, kind snapshot.Kind) (group int, countries []countryLevel) {
	values := data.Values(kind)
	best := make([][]int32, len(data.Countries)) // up to the largest group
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
			if len(v) < group {
				continue
			}
			countries = append(countries, countryLevel{
				country: c,
				median:  float64(v[(group-1)/2]+v[group/2]) / 2,
				fastest: v[0], last: v[group-1],
				people: people[c],
			})
		}
		if len(countries) >= enoughCountries {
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

// buildStrongest returns a page for each event and kind that can be compared.
func buildStrongest(data *snapshot.Snapshot) ([]*strongest, error) {
	var pages []*strongest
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
			group, countries := compareCountries(data, ranking, kind)
			if len(countries) == 0 {
				continue
			}
			p := &strongest{Event: e.Name, event: e, kind: kind, group: group, countries: countries}
			p.Path = "/countries/strongest/" + e.ID + "/" + kindName(kind)
			p.Chart = p.draw(data)
			pages = append(pages, p)
		}
	}
	for _, p := range pages {
		p.link(pages)
	}
	return pages, nil
}

// link fills the links to the other pages. Those to another event keep the kind
// of result if they can.
func (p *strongest) link(pages []*strongest) {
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

// draw makes the chart of the first countries.
func (p *strongest) draw(data *snapshot.Snapshot) *chart {
	countries := p.countries[:min(len(p.countries), maxBars)]
	unit := valueUnit(p.event, p.kind, countries[len(countries)-1].median)
	var bars []bar
	used := map[int]bool{}
	for _, c := range countries {
		country := data.Countries[c.country]
		used[country.Continent] = true
		bars = append(bars, bar{
			Name:  country.Name,
			Color: slug(data.Continents[country.Continent].Name),
			Value: c.median * unit.scale,
			Text:  unit.format(c.median),
			Tip: []string{
				unit.format(c.median) + " median of its best " + strconv.Itoa(p.group),
				unit.format(float64(c.fastest)) + " best",
				unit.format(float64(c.last)) + " number " + strconv.Itoa(p.group),
				formatCount(c.people) + " people",
			},
			Row: []string{unit.format(float64(c.fastest)), unit.format(float64(c.last)), formatCount(c.people)},
		})
	}
	highest := bars[len(bars)-1].Value
	c := barChart("Strongest countries",
		fmt.Sprintf("Median of the %d best %s %ss of each country, in %s. Lower is better.", p.group, p.event.Name, kindName(p.kind), unit.name),
		bars, unit.step(highest), unit.axis)
	c.Head = []string{"Country", "Median", "Best", "Number " + strconv.Itoa(p.group), "People"}
	for i, continent := range data.Continents {
		if used[i] {
			c.Legend = append(c.Legend, legend{slug(continent.Name), continent.Name})
		}
	}
	return c
}

// unit is how a chart writes the values of an event.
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
		func(highest float64) float64 {
			for _, step := range []float64{15, 30, 60, 120, 300, 600, 1200} {
				if highest <= 5*step {
					return step
				}
			}
			return 3600
		}}
}

// clock writes seconds as m:ss.
func clock(seconds float64) string {
	s := int(math.Round(seconds))
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// slug turns a name into a class.
func slug(name string) string { return strings.ReplaceAll(strings.ToLower(name), " ", "-") }
