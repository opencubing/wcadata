package web

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// section is a page of charts under one of the items of the menu.
type section struct {
	Path, Name     string // Name is the text of the menu
	Heading, Intro string
	Pills          []link   // to similar pages, or to the index
	Cards          []*chart // small ones, side by side
	Charts         []*chart
	Index          []group // all the pages of the section, after the charts
}

// levelPath is the section that the menu shows as a button.
const levelPath = "/level"

// levelLimits are the averages, in seconds, that cubers set as goals.
var levelLimits = []int{6, 8, 10, 12, 15, 20, 25, 30, 40, 60}

// retentionYears are the years after the first competition that the chart shows.
var retentionYears = []int{1, 2, 3, 4, 5, 7}

// buildSections returns the sections that have something to show. The one of
// countries starts with the chart of lead, which may be nil.
func buildSections(data *snapshot.Snapshot, lead *fastest, uses []eventUse, competitions []int) ([]*section, error) {
	popular, err := popularEvents(data)
	if err != nil {
		return nil, err
	}
	events := &section{Path: "/events", Name: "Events", Heading: "Speedcubing by event",
		Intro: "Almost everyone solves the 3x3x3. This is what happens in the others."}
	events.add("popular", "Most popular", popular)
	events.add("growing", "Growing", growingEvents(data, uses))
	events.add("failed", "Most failed", failedRounds(data, uses))

	countries := &section{Path: "/countries", Name: "Countries", Heading: "Speedcubing by country",
		Intro: "Which countries are the fastest, who has the best people and where the most are starting."}
	if lead != nil {
		c := *lead.Chart
		c.Title = "Which countries are the fastest?"
		c.More = &link{Path: lead.Path, Text: "See all events"}
		countries.add("fastest", "Fastest countries", &c)
	}
	people := &section{Path: "/people", Name: "People", Heading: "The people who compete",
		Intro: "Who does it the most, who breaks the records and how everyone improves."}
	people.add("competitions", "Most competitions", mostCompetitions(data, competitions))
	people.add("records", "World records", worldRecords(data))
	level := &section{Path: levelPath, Name: "Find your level", Heading: "How good is your time?",
		Intro: "Look for your average and see how many people are as fast."}
	if cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" }); cube >= 0 {
		top, err := topCountries(data, cube)
		if err != nil {
			return nil, err
		}
		shares, err := levelShares(data, cube)
		if err != nil {
			return nil, err
		}
		countries.add("top", "World top 100", top)
		people.add("practice", "Practice", practice(data, cube))
		people.add("finals", "Finals", slowerFinals(data, cube))
		level.add("", "", shares)
	}
	countries.add("growing", "Growing", growingCountries(data))

	trends := &section{Path: "/trends", Name: "Trends", Heading: "How speedcubing changes",
		Intro: "How many people compete, how many arrive and how many of them stay."}
	trends.add("competitors", "Competitors", competitors(data))
	trends.add("new", "New competitors", newcomers(data))
	trends.add("staying", "Who keeps competing", retention(data))

	all := []*section{events, countries, people, trends, level}
	return slices.DeleteFunc(all, func(s *section) bool { return len(s.Charts) == 0 }), nil
}

// add puts a chart in the page, unless there is none. The menu links to it.
func (s *section) add(id, name string, c *chart) {
	if c != nil {
		c.ID, c.Name = id, name
		s.Charts = append(s.Charts, c)
	}
}

// careers returns the first and the last competition of each person. Those
// without results have the number of competitions as the first one.
func careers(data *snapshot.Snapshot) (debut, last []uint32) {
	debut, last = make([]uint32, len(data.PersonID)), make([]uint32, len(data.PersonID))
	for i := range debut {
		debut[i] = uint32(len(data.CompetitionDate))
	}
	// Competitions are sorted by date, so the first one has the lowest index.
	for i, p := range data.ResultPerson {
		c := data.ResultCompetition[i]
		debut[p], last[p] = min(debut[p], c), max(last[p], c)
	}
	return debut, last
}

// yearsAgo returns the day of the export some years earlier, as YYYYMMDD. It may
// be a February 29 that did not exist, which still compares well with others.
func yearsAgo(data *snapshot.Snapshot, years int) uint32 {
	y, m, d := data.ExportDate.UTC().Date()
	return uint32((y-years)*10000 + int(m)*100 + d)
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
	c := countChart("Which events are the most popular?", "People with at least one valid result in each event.", "orange", bars)
	c.Head = []string{"Event", "People"}
	return c, nil
}

// competitionCounts returns in how many competitions each person took part.
func competitionCounts(data *snapshot.Snapshot) []int {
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

	return competitions
}

// mostCompetitions compares the people who have been to the most competitions.
func mostCompetitions(data *snapshot.Snapshot, competitions []int) *chart {
	bars := personBars(data, competitions, "competitions")
	if len(bars) == 0 {
		return nil
	}
	c := countChart("Who has competed the most?", "Competitions in which each person has taken part.", "green", bars)
	c.Head = []string{"Person", "Competitions", "Country"}
	return c
}

// competitors counts the people of each year, in any event.
func competitors(data *snapshot.Snapshot) *chart {
	first, years := chartYears(data)
	if len(years) == 0 {
		return nil
	}
	counts := make([]int, len(years))
	for _, competed := range peopleByYear(data, 0, len(data.ResultPerson), first) {
		addYears(counts, competed)
	}
	return yearBars("How many people compete each year?", "People who competed in each year, in any event."+unfinishedYear(data), "blue", years, counts, "people")
}

// newcomers counts people by the year of their first competition.
func newcomers(data *snapshot.Snapshot) *chart {
	first, years := chartYears(data)
	if len(years) == 0 {
		return nil
	}
	debut, _ := careers(data)
	counts := make([]int, len(years))
	for _, c := range debut {
		if int(c) == len(data.CompetitionDate) {
			continue // a person without results
		}
		if y := int(data.CompetitionDate[c]/10000) - first; y >= 0 {
			counts[y]++
		}
	}
	c := yearBars("How many people start each year?", "People who competed for the first time in each year."+unfinishedYear(data), "blue", years, counts, "new people")
	c.Head = []string{"Year", "New people"}
	return c
}

// retention shows how many people still compete some years after they started.
func retention(data *snapshot.Snapshot) *chart {
	// Someone who started later has not had time to reach the last column.
	const firstStart = 2010
	lastStart := data.ExportDate.UTC().Year() - retentionYears[len(retentionYears)-1] - 1
	debut, last := careers(data)
	total := 0
	stayed := make([]int, len(retentionYears))
	for p, c := range debut {
		if int(c) == len(data.CompetitionDate) {
			continue // a person without results
		}
		start, end := int(data.CompetitionDate[c]), int(data.CompetitionDate[last[p]])
		if y := start / 10000; y < firstStart || y > lastStart {
			continue
		}
		total++
		for i, n := range retentionYears {
			if end >= start+n*10000 {
				stayed[i]++
			}
		}
	}
	if total == 0 {
		return nil
	}
	var bars []bar
	for i, n := range stayed {
		name := strconv.Itoa(retentionYears[i]) + " years later"
		if retentionYears[i] == 1 {
			name = "1 year later"
		}
		share := 100 * float64(n) / float64(total)
		text := percent(share, n)
		bars = append(bars, bar{Name: name, Value: share, Text: text,
			Tip: []string{text + " of people", formatCount(n) + " people"}, Row: []string{formatCount(n)}})
	}
	c := percentChart("Who keeps competing?", fmt.Sprintf("Share of the %s people who started from %d to %d and still competed that long after, or later.",
		formatCount(total), firstStart, lastStart), "blue", bars)
	c.Head = []string{"Since the first competition", "Share", "People"}
	return c
}

// levelShares shows which part of the people has a best average under each limit.
func levelShares(data *snapshot.Snapshot, cube int) (*chart, error) {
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
		text := percent(share, n)
		bars = append(bars, bar{
			Name: "Under " + strconv.Itoa(levelLimits[i]), Value: share, Text: text,
			Tip: []string{text + " of people", formatCount(n) + " people"},
			Row: []string{formatCount(n)},
		})
	}
	c := percentChart("How you compare", fmt.Sprintf("Share of the %s people with a %s average whose best is under each time, in seconds.",
		formatCount(total), data.Events[cube].Name), "orange", bars)
	c.Head = []string{"Average in seconds", "Share", "People"}
	return c, nil
}

// largest returns the indexes of the highest counts, without zeros.
func largest(counts []int) []int {
	order := make([]int, len(counts))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return descending(counts[a], counts[b]) })
	order = order[:min(len(order), maxBars)]
	return slices.DeleteFunc(order, func(i int) bool { return counts[i] == 0 })
}

// descending compares two numbers for a sort that puts the highest first.
func descending[T cmp.Ordered](a, b T) int { return cmp.Compare(b, a) }

// personBars are the people with the highest counts.
func personBars(data *snapshot.Snapshot, counts []int, things string) []bar {
	var bars []bar
	for _, p := range largest(counts) {
		country := data.Countries[data.PersonCountry[p]].Name
		b := countBar(data.PersonName.At(p), counts[p], things)
		b.Tip, b.Row = append(b.Tip, country), []string{country}
		bars = append(bars, b)
	}
	return bars
}

// percent writes the share that a count is of a total.
func percent(share float64, count int) string {
	if count > 0 && share < 0.05 {
		return "<0.1%"
	}
	return fmt.Sprintf("%.1f%%", share)
}

// growthBar is a bar for a count that went up.
func growthBar(name string, growth float64, before int, when string, after int, since string) bar {
	text := fmt.Sprintf("+%.0f%%", growth)
	return bar{Name: name, Value: growth, Text: text,
		Tip: []string{text, formatCount(after) + " " + since, formatCount(before) + " " + when},
		Row: []string{formatCount(before), formatCount(after)}}
}

// percentChart compares percentages.
func percentChart(title, note, color string, bars []bar) *chart {
	highest := 0.0
	for _, b := range bars {
		highest = max(highest, b.Value)
	}
	c := barChart(title, note, bars, max(1, axisStep(highest)), func(v float64) string { return formatCount(int(v)) + "%" })
	c.Color = color
	return c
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
