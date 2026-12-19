package web

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// section is a page with one chart that the menu leads to.
type section struct {
	Path, Name     string // Name is the text of the menu
	Heading, Intro string
	Chart          *chart
}

// levelPath is the section that the menu shows as a button.
const levelPath = "/level"

// levelLimits are the averages, in seconds, that cubers set as goals.
var levelLimits = []int{6, 8, 10, 12, 15, 20, 25, 30, 40, 60}

// buildSections returns the sections that have something to show.
func buildSections(data *snapshot.Snapshot) ([]*section, error) {
	events, err := popularEvents(data)
	if err != nil {
		return nil, err
	}
	level, err := levelShares(data)
	if err != nil {
		return nil, err
	}
	all := []*section{
		{"/events", "Events", "Which events do people choose?",
			"Almost everyone solves the 3x3x3. This shows how many go on to the other events.", events},
		{"/people", "People", "Who has competed the most?",
			"Some people make competitions a way of life. These are the ones with the most.", mostCompetitions(data)},
		{"/trends", "Trends", "How many people start each year?",
			"Each person counts once, in the year of their first competition.", newcomers(data)},
		{levelPath, "Find your level", "How good is your time?",
			"Look for your average and see how many people are as fast.", level},
	}
	return slices.DeleteFunc(all, func(s *section) bool { return s.Chart == nil }), nil
}

// popularEvents counts the people with a valid result in each event.
func popularEvents(data *snapshot.Snapshot) (*chart, error) {
	type eventPeople struct {
		name   string
		people int
	}
	var events []eventPeople
	for i, e := range data.Events {
		ranking, err := data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return nil, err
		}
		if _, people := data.Page(ranking, snapshot.Single, snapshot.Region{}, 0, 0); people > 0 {
			events = append(events, eventPeople{e.Name, people})
		}
	}
	if len(events) == 0 {
		return nil, nil
	}
	slices.SortStableFunc(events, func(a, b eventPeople) int { return cmp.Compare(b.people, a.people) })
	var bars []bar
	for _, e := range events {
		bars = append(bars, countBar(e.name, e.people, "people"))
	}
	c := countChart("Most popular events", "People with at least one valid result in each event.", "orange", bars)
	c.Head = []string{"Event", "People"}
	return c, nil
}

// mostCompetitions compares the people who have been to the most competitions.
func mostCompetitions(data *snapshot.Snapshot) *chart {
	if len(data.ResultPerson) == 0 {
		return nil
	}
	// Results are sorted by event first. Going through them by competition
	// counts each person once without a set of seven million pairs.
	next := make([]uint32, len(data.CompetitionDate)+1)
	for _, c := range data.ResultCompetition {
		next[c+1]++
	}
	for i := 1; i < len(next); i++ {
		next[i] += next[i-1]
	}
	byCompetition := make([]uint32, len(data.ResultPerson))
	for i, c := range data.ResultCompetition {
		byCompetition[next[c]] = uint32(i)
		next[c]++
	}
	competitions := make([]int, len(data.PersonID))
	last := make([]uint32, len(data.PersonID)) // competition counted last, plus one
	for _, i := range byCompetition {
		p, c := data.ResultPerson[i], data.ResultCompetition[i]+1
		if last[p] != c {
			last[p] = c
			competitions[p]++
		}
	}

	people := make([]int, len(competitions))
	for i := range people {
		people[i] = i
	}
	slices.SortFunc(people, func(a, b int) int {
		return cmp.Or(cmp.Compare(competitions[b], competitions[a]), cmp.Compare(a, b))
	})
	var bars []bar
	for _, p := range people[:min(len(people), maxBars)] {
		if competitions[p] == 0 {
			break
		}
		country := data.Countries[data.PersonCountry[p]].Name
		b := countBar(data.PersonName.At(p), competitions[p], "competitions")
		b.Tip, b.Row = append(b.Tip, country), []string{country}
		bars = append(bars, b)
	}
	c := countChart("Most competitions", "Competitions in which each person has taken part.", "green", bars)
	c.Head = []string{"Person", "Competitions", "Country"}
	return c
}

// newcomers counts people by the year of their first competition.
func newcomers(data *snapshot.Snapshot) *chart {
	first, years := chartYears(data)
	if len(years) == 0 {
		return nil
	}
	// Competitions are sorted by date, so the first one has the lowest index.
	debut := make([]uint32, len(data.PersonID))
	for i := range debut {
		debut[i] = uint32(len(data.CompetitionDate))
	}
	for i, p := range data.ResultPerson {
		debut[p] = min(debut[p], data.ResultCompetition[i])
	}
	counts := make([]int, len(years))
	for _, c := range debut {
		if int(c) == len(data.CompetitionDate) {
			continue // a person without results
		}
		if y := int(data.CompetitionDate[c]/10000) - first; y >= 0 {
			counts[y]++
		}
	}
	var bars []bar
	for i, n := range counts {
		bars = append(bars, countBar(years[i], n, "new people"))
	}
	c := countChart("New competitors", "People who competed for the first time in each year."+unfinishedYear(data), "blue", bars)
	c.Head = []string{"Year", "New people"}
	return c
}

// levelShares shows which part of the people has a best average under each limit.
func levelShares(data *snapshot.Snapshot) (*chart, error) {
	cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" })
	if cube < 0 {
		return nil, nil
	}
	ranking, err := data.Ranking(cube, snapshot.Average, 0)
	if err != nil {
		return nil, err
	}
	total := 0
	under := make([]int, len(levelLimits))
	for i, result := range ranking.Result {
		if !ranking.WorldBest(i) {
			continue
		}
		total++
		for j, limit := range levelLimits {
			if int(data.ResultAverage[result]) < limit*100 {
				under[j]++
			}
		}
	}
	if total == 0 {
		return nil, nil
	}
	var bars []bar
	for i, n := range under {
		share := 100 * float64(n) / float64(total)
		text := fmt.Sprintf("%.1f%%", share)
		if n > 0 && share < 0.05 {
			text = "<0.1%"
		}
		bars = append(bars, bar{
			Name: "Under " + strconv.Itoa(levelLimits[i]), Value: share, Text: text,
			Tip: []string{text + " of people", formatCount(n) + " people"},
			Row: []string{formatCount(n)},
		})
	}
	c := barChart("How you compare", fmt.Sprintf("Share of the %s people with a %s average whose best is under each time, in seconds.",
		formatCount(total), data.Events[cube].Name), bars, 20, func(v float64) string { return strconv.Itoa(int(v)) + "%" })
	c.Color = "orange"
	c.Head = []string{"Average in seconds", "Share", "People"}
	return c, nil
}

// countBar is a bar for a number of things.
func countBar(name string, n int, things string) bar {
	return bar{Name: name, Value: float64(n), Text: formatCount(n), Tip: []string{formatCount(n) + " " + things}}
}

// countChart compares numbers of things.
func countChart(title, note, color string, bars []bar) *chart {
	highest := 0.0
	for _, b := range bars {
		highest = max(highest, b.Value)
	}
	c := barChart(title, note, bars, max(1, axisStep(highest)), func(v float64) string { return compact(int(v)) })
	c.Color = color
	return c
}

// unfinishedYear warns that the last year of a chart is still growing.
func unfinishedYear(data *snapshot.Snapshot) string {
	if data.LastYear != data.ExportDate.UTC().Year() {
		return ""
	}
	return fmt.Sprintf(" %d is not over yet.", data.LastYear)
}
