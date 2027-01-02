// Package analysis works out what each page shows: its charts, its findings and the facts about a person.
package analysis

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func FastestFor(countries []*Fastest, event string, kind snapshot.Kind) *Fastest {
	for _, f := range countries {
		if f.WCAEvent.ID == event && f.Kind == kind {
			return f
		}
	}
	return nil
}

func CountryScatter(data *snapshot.Snapshot, f *Fastest, target *chart.ScatterTarget) *chart.Chart {
	if f == nil || len(f.countries) < 2 {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart { return localCountryScatter(l, data, f, target) })
}

func localCountryScatter(l locale.Locale, data *snapshot.Snapshot, f *Fastest, target *chart.ScatterTarget) *chart.Chart {
	unit := valueUnit(f.WCAEvent, f.Kind, f.countries[len(f.countries)-1].median)
	points := make([]chart.ScatterPoint, 0, len(f.countries))
	indexes := make([]int, 0, len(f.countries))
	for _, level := range f.countries {
		country := data.Countries[level.country]
		indexes = append(indexes, level.country)
		points = append(points, chart.ScatterPoint{
			Name: l.Region(country.ISO2, country.Name),
			X:    float64(level.people),
			Y:    level.median * unit.scale,
			Text: l.Decimal(unit.format(level.median)),
			Tip: []string{
				l.Text("%s people", l.Count(level.people)),
				l.Text("%s best", l.Decimal(unit.format(float64(level.fastest)))),
				l.Text("median of its best %d", f.Group),
			},
			Row: []string{
				locale.FormatCount(level.people),
				unit.format(level.median),
				unit.format(float64(level.fastest)),
				strconv.Itoa(f.Group),
			},
			Class: slug(data.Continents[data.Countries[level.country].Continent].Name),
			Icon:  strings.ToLower(country.ISO2),
		})
	}
	c := chart.LocalLogScatter(l,
		"Which countries have many fast people?",
		l.Text("Each point compares a country's number of competitors with a valid %s %s and the median result of its top %d, in %s. Equal steps across the horizontal axis represent tenfold increases.",
			EventInSentence(l, f.WCAEvent), l.Text(KindName(f.Kind)), f.Group, l.Text(unit.name)),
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

func highlightCountryDepth(data *snapshot.Snapshot, f *Fastest, c *chart.Chart) {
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
	decorate := func(c *chart.Chart, l locale.Locale) {
		c.Dots[poland].Tag, c.Dots[canada].Tag = l.Region("PL", "Poland"), l.Region("CA", "Canada")
		c.Dots[poland].TagLeft = c.Dots[poland].X <= c.Dots[canada].X
		c.Dots[canada].TagLeft = !c.Dots[poland].TagLeft
		c.Observation = l.Text("Poland's top %d have a median of %s s, compared with %s s in Canada. Their pools of competitors with a valid average are %s and %s, respectively. This compares the top group, not the typical competitor.",
			f.Group, l.Decimal(fmt.Sprintf("%.2f", pl.median/100)), l.Decimal(fmt.Sprintf("%.2f", ca.median/100)), l.Count(pl.people), l.Count(ca.people))
	}
	decorate(c, locale.Locale{Tag: "en"})
	if build := c.Localized; build != nil {
		c.Localized = func(l locale.Locale) *chart.Chart {
			local := build(l)
			decorate(local, l)
			return local
		}
	}
}
