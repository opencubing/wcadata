package analysis

import (
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func careerDNFs(data *snapshot.Snapshot) *chart.Chart {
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
	type leader struct {
		chart.Bar
		starts int
		rate   string
	}
	var leaders []leader
	var countries []int
	rows := make([][]string, 0, len(people))
	totalDNFs := 0
	for _, p := range people {
		n := int(data.PersonDNFs[p])
		totalDNFs += n
		starts := n + valid[p]
		rate := locale.Percent(100*float64(n)/float64(starts), starts)
		name := data.PersonName.At(p)
		rows = append(rows, []string{name, string(data.PersonID[p][:]), strconv.Itoa(n), strconv.Itoa(valid[p]), rate})
		if len(leaders) < MaxBars {
			country := int(data.PersonCountry[p])
			b := inCountry(data, country, countBar(name, n, "DNF attempts"))
			b.Path = profile(data, p)
			leaders = append(leaders, leader{b, starts, rate})
			countries = append(countries, country)
		}
	}
	nPeople, legend := len(people), continentLegend(data, countries)
	hasValid := slices.ContainsFunc(valid, func(n int) bool { return n > 0 })
	c := chart.Localized(func(l locale.Locale) *chart.Chart {
		bars := make([]chart.Bar, len(leaders))
		for i, leader := range leaders {
			b := leader.Bar
			b.Text = l.Count(int(b.Value))
			b.Tip = []string{l.Text("DNF attempts"), l.Text("%s of %s attempts started", l.PercentText(leader.rate), l.Count(leader.starts))}
			bars[i] = b
		}
		c := countChart("Who recorded the most DNF attempts?",
			l.Text("All-time totals of individual attempts marked Did Not Finish across all exported events, including retired events. DNSs and missing attempts are excluded. The DNF rate uses only valid attempts and DNFs. A high count can reflect more attempts, not a higher rate."), "green", bars)
		c.Head = l.Labels("Competitor", "WCA ID", "DNF attempts", "Valid attempts", "DNF rate")
		c.Rows = rows
		c.Legend = legend
		c.Observation = l.Text("The export records %s DNF attempts across %s competitors.", l.Count(totalDNFs), l.Count(nPeople))
		if hasValid {
			c.More = &chart.Link{Path: "/events#solves-by-person", Text: "Compare valid attempts by competitor"}
		}
		return c
	})
	c.Forget = func() {
		rows = slices.Clone(rows[:len(leaders)])
		c.Rows = rows
	}
	return c
}
