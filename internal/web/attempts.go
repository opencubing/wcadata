package web

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func careerDNFs(data *snapshot.Snapshot) *chart {
	var people []int
	for p, n := range data.PersonDNFs {
		if n > 0 {
			people = append(people, p)
		}
	}
	if len(people) == 0 {
		return nil
	}
	slices.SortStableFunc(people, func(a, b int) int {
		return descending(data.PersonDNFs[a], data.PersonDNFs[b])
	})

	valid := make([]int, len(data.PersonID))
	for i, n := range data.ResultValidAttempts {
		valid[data.ResultPerson[i]] += int(n)
	}
	var bars []bar
	var countries []int
	rows := make([][]string, 0, len(people))
	totalDNFs := 0
	for _, p := range people {
		n := int(data.PersonDNFs[p])
		totalDNFs += n
		starts := n + valid[p]
		rate := percent(100*float64(n)/float64(starts), starts)
		name := data.PersonName.At(p)
		rows = append(rows, []string{name, string(data.PersonID[p][:]), strconv.Itoa(n), strconv.Itoa(valid[p]), rate})
		if len(bars) < maxBars {
			country := int(data.PersonCountry[p])
			b := inCountry(data, country, countBar(name, n, "DNF attempts"))
			b.Path = profile(data, p)
			b.Tip = append(b.Tip, rate+" of "+formatCount(starts)+" attempts started")
			bars = append(bars, b)
			countries = append(countries, country)
		}
	}
	c := countChart("Who recorded the most DNF attempts?",
		"All-time totals of individual attempts marked Did Not Finish across all exported events, including retired events. DNSs and missing attempts are excluded. The DNF rate uses only valid attempts and DNFs. A high count can reflect more attempts, not a higher rate.", "green", bars)
	c.Head = []string{"Competitor", "WCA ID", "DNF attempts", "Valid attempts", "DNF rate"}
	c.Rows = rows
	c.Legend = continentLegend(data, countries)
	c.Observation = fmt.Sprintf("The export records %s DNF attempts across %s competitors.", formatCount(totalDNFs), formatCount(len(people)))
	if slices.ContainsFunc(valid, func(n int) bool { return n > 0 }) {
		c.More = &link{Path: "/events#solves-by-person", Text: "Compare valid attempts by competitor"}
	}
	return c
}
