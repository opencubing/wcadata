package web

import (
	"fmt"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	solveLeaders   = 10
	allSolveEvents = -1
)

func eventSolves(data *snapshot.Snapshot, event int) []*chart {
	if len(data.ResultValidAttempts) == 0 {
		return nil
	}
	global := event == allSolveEvents
	from, to := 0, len(data.ResultValidAttempts)
	unit := "valid attempts"
	note := "All-time official competition totals. DNFs, DNSs and missing attempts do not count."
	if global {
		note += " Includes all events in the export, including retired events. Each valid Multi-Blind attempt counts once, not once per cube."
	} else {
		from, to = data.EventResults(event)
		switch data.Events[event].Format {
		case "time":
			unit = "valid solves"
		case "multi":
			note += " A Multi-Blind attempt counts once, not once per cube."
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
	var countryBars, personBars []bar
	countryOrder, personOrder := largest(byCountry), largest(byPerson)
	for _, i := range countryOrder[:min(solveLeaders, len(countryOrder))] {
		b := solveShareBar(data.Countries[i].Name, byCountry[i], total, unit)
		countryBars = append(countryBars, inCountry(data, i, b))
	}
	for _, i := range personOrder[:min(solveLeaders, len(personOrder))] {
		b := inCountry(data, int(data.PersonCountry[i]), countBar(data.PersonName.At(i), byPerson[i], unit))
		b.Row = []string{string(data.PersonID[i][:])}
		b.Path = profile(data, i)
		personBars = append(personBars, b)
	}
	makeChart := func(title, note string, bars []bar, label, extra string) *chart {
		c := countChart(title, note, "", bars)
		countLabel := "Valid solves"
		if unit == "valid attempts" {
			countLabel = "Valid attempts"
		}
		c.Head = []string{label, countLabel, extra}
		for i := range c.Rows {
			c.Rows[i][1] = strconv.Itoa(int(bars[i].Value))
		}
		return c
	}
	countries := makeChart("Which countries recorded the most "+unit+"?",
		note+" Each attempt counts for the country represented in that result, not the host country.", countryBars, "Country", "World share")
	countries.ID, countries.Name = "solves-by-country", "Countries by volume"
	countries.Observation = fmt.Sprintf("%s recorded %s of the %s worldwide.", countryBars[0].Name, countryBars[0].Text, formatCount(total))
	people := makeChart("Who recorded the most "+unit+"?",
		note+" Each WCA ID keeps its total across rounds and changes of country.", personBars, "Competitor", "WCA ID")
	people.ID, people.Name = "solves-by-person", "Competitors by volume"
	people.Observation = fmt.Sprintf("%s recorded %s %s.", personBars[0].Name, personBars[0].Text, unit)
	if !global {
		return []*chart{countries, people}
	}

	byContinent := make([]int, len(data.Continents))
	for i, n := range byCountry {
		byContinent[data.Countries[i].Continent] += n
	}
	var continentBars []bar
	for _, i := range largest(byContinent) {
		continentBars = append(continentBars, solveShareBar(data.Continents[i].Name, byContinent[i], total, unit))
	}
	continents := makeChart("How are valid attempts distributed across continents?",
		note+" Continents follow the WCA grouping of the represented country.", continentBars, "Continent", "World share")
	continents.ID, continents.Name, continents.Color = "solves-by-continent", "Continents by volume", "blue"
	continents.Observation = fmt.Sprintf("%s accounts for %s of valid attempts worldwide.", continentBars[0].Name, continentBars[0].Row[0])
	for i := range continents.Bands {
		continents.Bands[i].Focus = true
	}
	return []*chart{countries, continents, people}
}

func solveShareBar(name string, count, total int, unit string) bar {
	b := countBar(name, count, unit)
	share := percent(100*float64(count)/float64(total), count)
	b.Tip = append(b.Tip, share+" of the worldwide total")
	b.Row = []string{share}
	return b
}
