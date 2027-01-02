package analysis

import (
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	solveLeaders   = 10
	allSolveEvents = -1
)

func eventSolves(data *snapshot.Snapshot, event int) []*chart.Chart {
	if len(data.ResultValidAttempts) == 0 {
		return nil
	}
	global := event == allSolveEvents
	from, to := 0, len(data.ResultValidAttempts)
	unit := "valid attempts"
	multi := false
	if !global {
		from, to = data.EventResults(event)
		switch data.Events[event].Format {
		case "time":
			unit = "valid solves"
		case "multi":
			multi = true
		}
	}
	byCountry, byPerson := make([]int, len(data.Countries)), make([]int, len(data.PersonID))
	total := 0
	for i := from; i < to; i++ {
		n := int(data.ResultValidAttempts[i])
		byCountry[data.ResultCountry[i]] += n
		byPerson[data.ResultPerson[i]] += n
		total += n
	}
	if total == 0 {
		return nil
	}
	note := func(l locale.Locale) string {
		text := l.Text("All-time official competition totals. DNFs, DNSs and missing attempts do not count.")
		if global {
			text += " " + l.Text("Includes all events in the export, including retired events. Each valid Multi-Blind attempt counts once, not once per cube.")
		} else if multi {
			text += " " + l.Text("A Multi-Blind attempt counts once, not once per cube.")
		}
		return text
	}
	countryOrder, personOrder := largest(byCountry), largest(byPerson)
	countryOrder, personOrder = countryOrder[:min(solveLeaders, len(countryOrder))], personOrder[:min(solveLeaders, len(personOrder))]
	var countryLeaders, personLeaders []chart.Bar
	for _, i := range countryOrder {
		b := solveShareBar((locale.Locale{Tag: "en"}), data.Countries[i].Name, byCountry[i], total, unit)
		countryLeaders = append(countryLeaders, inCountry(data, i, b))
	}
	for _, i := range personOrder {
		b := inCountry(data, int(data.PersonCountry[i]), countBar(data.PersonName.At(i), byPerson[i], unit))
		b.Row, b.Path = []string{string(data.PersonID[i][:])}, profile(data, i)
		personLeaders = append(personLeaders, b)
	}
	countLabel := "Valid solves"
	if unit == "valid attempts" {
		countLabel = "Valid attempts"
	}
	makeChart := func(l locale.Locale, title, note string, bars []chart.Bar, label, extra string) *chart.Chart {
		c := countChart(title, note, "", bars)
		c.Head = l.Labels(label, countLabel, extra)
		for i := range c.Rows {
			c.Rows[i][1] = strconv.Itoa(int(bars[i].Value))
		}
		return c
	}
	countries := chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, b := range countryLeaders {
			local := solveShareBar(l, l.Region(strings.ToUpper(b.Icon), b.Name), int(b.Value), total, unit)
			local.Icon, local.Color = b.Icon, b.Color
			bars = append(bars, local)
		}
		c := makeChart(l, "Which countries recorded the most "+unit+"?",
			note(l)+" "+l.Text("Each attempt counts for the country represented in that result, not the host country."), bars, "Country", "World share")
		c.ID, c.Name = "solves-by-country", "Countries by volume"
		c.Observation = l.Text("%s recorded %s of the %s worldwide.", bars[0].Name, bars[0].Text, l.Count(total))
		return c
	})
	people := chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, b := range personLeaders {
			b.Text, b.Tip = l.Count(int(b.Value)), []string{l.Text(unit)}
			bars = append(bars, b)
		}
		c := makeChart(l, "Who recorded the most "+unit+"?",
			note(l)+" "+l.Text("Each WCA ID keeps its total across rounds and changes of country."), bars, "Competitor", "WCA ID")
		c.ID, c.Name = "solves-by-person", "Competitors by volume"
		c.Observation = l.Text("%s recorded %s %s.", bars[0].Name, bars[0].Text, l.Text(unit))
		return c
	})
	if !global {
		return []*chart.Chart{countries, people}
	}

	byContinent := make([]int, len(data.Continents))
	for i, n := range byCountry {
		byContinent[data.Countries[i].Continent] += n
	}
	continentOrder := largest(byContinent)
	continents := chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, i := range continentOrder {
			bars = append(bars, solveShareBar(l, l.Text(data.Continents[i].Name), byContinent[i], total, unit))
		}
		c := makeChart(l, "How are valid attempts distributed across continents?",
			note(l)+" "+l.Text("Continents follow the WCA grouping of the represented country."), bars, "Continent", "World share")
		c.ID, c.Name, c.Color = "solves-by-continent", "Continents by volume", "blue"
		c.Observation = l.Text("%s accounts for %s of valid attempts worldwide.", bars[0].Name, l.PercentText(bars[0].Row[0]))
		for i := range c.Bands {
			c.Bands[i].Focus = true
		}
		return c
	})
	return []*chart.Chart{countries, continents, people}
}

func solveShareBar(l locale.Locale, name string, count, total int, unit string) chart.Bar {
	b := countBar(name, count, l.Text(unit))
	b.Text = l.Count(count)
	share := locale.Percent(100*float64(count)/float64(total), count)
	b.Tip = append(b.Tip, l.Text("%s of the worldwide total", l.PercentText(share)))
	b.Row = []string{share}
	return b
}
