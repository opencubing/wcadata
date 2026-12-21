package web

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type section struct {
	Icon           string
	Path, Name     string
	Heading, Intro string
	Pills          []link
	Cards          []*chart
	Charts         []*chart
	Index          []group
	More           *link
}

const levelPath = "/level"
const comparePath = levelPath + "/333"
const compareName = "Compare results"

// Seconds.
var levelLimits = []int{6, 8, 10, 12, 15, 20, 25, 30, 40, 60}

var retentionYears = []int{1, 2, 3, 4, 5, 7}

// lead may be nil.
func buildSections(data *snapshot.Snapshot, lead *fastest, uses []eventUse, competitions, sizes []int) ([]*section, error) {
	popular, err := popularEvents(data)
	if err != nil {
		return nil, err
	}
	events := &section{Path: "/events", Name: "Events", Heading: "Speedcubing by event",
		Intro: "Compare speedcubing events by participation, how results have improved, and which puzzles competitors tend to enter together."}
	debutEvents, debutReturn, returnTiming := debutInsights(data, uses)
	events.add("popular", "Most popular", popular)
	events.add("growing", "Growing", growingEvents(data, uses))
	faster, distance, gap, err := compareEvents(data)
	if err != nil {
		return nil, err
	}
	events.add("faster", "Got faster", faster)
	events.add("distance", "Distance from fastest", distance)
	events.add("gap", "Single vs average", gap)
	together, err := eventTogether(data, uses)
	if err != nil {
		return nil, err
	}
	if popular != nil && together != nil {
		popular.More = &link{Path: "#together", Text: "See which events go together"}
	}
	events.add("together", "Events together", together)
	events.add("failed", "Most failed", failedRounds(data, uses))
	events.Charts = append(events.Charts, present(debutEvents)...)
	events.Charts = append(events.Charts, eventSolves(data, allSolveEvents)...)

	countries := &section{Path: "/countries", Name: "Countries", Heading: "Speedcubing by country",
		Intro: "Compare competitive depth, participation and retention across countries."}
	if lead != nil {
		c := *lead.Chart
		c.Title = "Which countries are the fastest?"
		c.More = &link{Path: lead.Path, Text: "See all events"}
		countries.add("fastest", "Fastest countries", &c)
		if lead.event.ID == "333" {
			var target *scatterTarget
			if lead.kind == snapshot.Average && lead.group == 100 {
				target = &scatterTarget{5000, 8, "5,000+ competitors and a sub-8 s median"}
			}
			size := countryScatter(data, lead, target)
			if size != nil && lead.kind == snapshot.Average {
				highlightCountryDepth(data, lead, size)
			}
			countries.add("size", "People and speed", size)
		}
	}
	people := &section{Path: "/people", Name: "People", Heading: "Speedcubing competitor statistics",
		Intro: "See how often speedcubers compete, how many events they enter, and how their results change with competition experience."}
	times := careerCompetitions(competitions)
	people.add("times", "Competitions per person", times)
	people.add("events", "Events per person", careerEvents(data))
	level := &section{Path: comparePath, Name: compareName, Heading: "How good is your time?",
		Intro: "Compare your 3x3 time with the distribution of competitors' best official WCA results. See what share of competitors has solved faster."}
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
		history, err := topHistory(data, cube)
		if err != nil {
			return nil, err
		}
		countries.add("top-history", "Top 100 over time", history)
		practiceChart := practice(data, cube)
		people.add("practice", "Practice", practiceChart)
		if times != nil && practiceChart != nil {
			times.More = &link{Path: "#practice", Text: "Compare results across competition visits"}
		}
		people.add("finals", "Finals", slowerFinals(data, cube))
		level.add("compare", "How you compare", shares)
	}
	attendanceLeaders := mostCompetitions(data, competitions)
	people.add("competitions", "Most competitions", attendanceLeaders)
	people.add("records", "World records", worldRecords(data))
	people.add("dnfs", "DNF volume", careerDNFs(data))
	people.Charts = append(people.Charts, present(debutReturn)...)
	people.add("return-timing", "When newcomers return", returnTiming)
	countries.add("growing", "Growing", growingCountries(data))
	countries.add("staying", "Who keeps competing", stayingCountries(data))
	countries.Charts = append(countries.Charts, present(calendarBalance(data, sizes))...)

	trends := &section{Path: "/trends", Name: "Trends", Heading: "Speedcubing competition trends",
		Intro: "See how many WCA competitions are held each year, how many speedcubers are new or returning, and how far the sport has spread."}
	competitors, staying := competitorStack(data), retention(data)
	if competitors != nil && staying != nil {
		competitors.More = &link{Path: "#staying", Text: "See who keeps competing"}
	}
	trends.add("competitors", "Competitors", competitors)
	trends.add("staying", "Who keeps competing", staying)
	held, size, months, reach := competitionTrends(data, sizes)
	if held != nil && size != nil {
		held.More = &link{Path: "#size", Text: "See how big competitions are"}
	}
	trends.add("held", "Competitions held", held)
	trends.add("size", "Competition size", size)
	trends.add("months", "By month", months)
	trends.add("seasonality", "Calendar by continent", calendarSeasonality(data, sizes))
	trends.Charts = append(trends.Charts, present(attendanceLeaders)...)
	trends.add("reach", "Countries competing", reach)
	trends.add("gender", "Women competing", genderTrend(data))
	trends.Charts = append(trends.Charts, present(visitsPerPerson(data, sizes))...)

	all := []*section{events, countries, people, trends, level}
	return slices.DeleteFunc(all, func(s *section) bool { return len(s.Charts) == 0 }), nil
}

func (s *section) add(id, name string, c *chart) {
	if c != nil {
		c.ID, c.Name = id, name
		s.Charts = append(s.Charts, c)
	}
}

// Without results, debut is the number of competitions.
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

// YYYYMMDD. A February 29 that did not exist still compares well.
func yearsAgo(data *snapshot.Snapshot, years int) uint32 {
	y, m, d := data.ExportDate.UTC().Date()
	return uint32((y-years)*10000 + int(m)*100 + d)
}

func popularEvents(data *snapshot.Snapshot) (*chart, error) {
	type eventPeople struct {
		event  snapshot.Event
		people int
	}
	var events []eventPeople
	for i, e := range data.Events {
		ranking, err := data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return nil, err
		}
		if _, people := data.Page(ranking, snapshot.Single, snapshot.Region{}, 0, 0); people > 0 {
			events = append(events, eventPeople{e, people})
		}
	}
	if len(events) == 0 {
		return nil, nil
	}
	slices.SortStableFunc(events, func(a, b eventPeople) int { return cmp.Compare(b.people, a.people) })
	var bars []bar
	for _, e := range events {
		b := countBar(e.event.Name, e.people, "people")
		b.Icon = e.event.ID
		bars = append(bars, b)
	}
	c := countChart("Which events are the most popular?", "Number of distinct competitors with a valid single in each event. A person can count in more than one event.", "orange", bars)
	c.Head = []string{"Event", "People"}
	return c, nil
}

func resultsByCompetition(data *snapshot.Snapshot) []uint32 {
	// Going by competition counts each person once, without a set of seven million pairs.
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
	return byCompetition
}

func competitionAttendance(data *snapshot.Snapshot) (visits, sizes []int) {
	return countAttendance(data, resultsByCompetition(data))
}

func countAttendance(data *snapshot.Snapshot, byCompetition []uint32) (visits, sizes []int) {
	visits, sizes = make([]int, len(data.PersonID)), make([]int, len(data.CompetitionDate))
	last := make([]uint32, len(data.PersonID)) // competition counted last, plus one
	for _, i := range byCompetition {
		p, c := data.ResultPerson[i], data.ResultCompetition[i]+1
		if last[p] != c {
			last[p] = c
			visits[p]++
			sizes[c-1]++
		}
	}
	return visits, sizes
}

func mostCompetitions(data *snapshot.Snapshot, competitions []int) *chart {
	bars := personBars(data, competitions, "competitions")
	if len(bars) == 0 {
		return nil
	}
	c := countChart("Who has competed the most?", "All-time totals from official results. Each competition counts once per person with a result entry, regardless of how many events or rounds they entered.", "green", bars)
	c.Head = []string{"Person", "Competitions", "Country"}
	c.Legend = personLegend(data, competitions)
	c.Observation = fmt.Sprintf("%s has competed in %s different competitions.", bars[0].Name, bars[0].Text)
	return c
}

func startsByCountry(data *snapshot.Snapshot, first, years int) [][]int {
	starts := make([][]int, len(data.Countries))
	for c := range starts {
		starts[c] = make([]int, years)
	}
	debut, _ := careers(data)
	for p, c := range debut {
		if int(c) == len(data.CompetitionDate) {
			continue
		}
		if y := int(data.CompetitionDate[c]/10000) - first; y >= 0 {
			starts[data.PersonCountry[p]][y]++
		}
	}
	return starts
}

func newcomerBars(data *snapshot.Snapshot, note, color string, first int, counts []int) *chart {
	c := yearBars(data, "How many people start each year?", note, color, yearNames(first, len(counts)), counts, "new people")
	c.Head = []string{"Year", "New people"}
	return c
}

// Someone who started later has not had time to reach the last column.
const firstRetentionStart = 2010

func lastRetentionStart(data *snapshot.Snapshot) int {
	return data.ExportDate.UTC().Year() - retentionYears[len(retentionYears)-1] - 1
}

type retained struct {
	people int
	stayed []int // by retentionYears
}

func (r retained) share(i int) float64 { return 100 * float64(r.stayed[i]) / float64(r.people) }

func retainedPeople(data *snapshot.Snapshot) (world retained, countries []retained) {
	world.stayed = make([]int, len(retentionYears))
	countries = make([]retained, len(data.Countries))
	for c := range countries {
		countries[c].stayed = make([]int, len(retentionYears))
	}
	debut, last := careers(data)
	for p, c := range debut {
		if int(c) == len(data.CompetitionDate) {
			continue
		}
		start, end := int(data.CompetitionDate[c]), int(data.CompetitionDate[last[p]])
		if y := start / 10000; y < firstRetentionStart || y > lastRetentionStart(data) {
			continue
		}
		country := &countries[data.PersonCountry[p]]
		world.people++
		country.people++
		for i, n := range retentionYears {
			if end >= start+n*10000 {
				world.stayed[i]++
				country.stayed[i]++
			}
		}
	}
	return world, countries
}

func retention(data *snapshot.Snapshot) *chart {
	world, _ := retainedPeople(data)
	if world.people == 0 {
		return nil
	}
	return retentionBars(data, world, "blue", nil)
}

// With a world, each bar is compared with it.
func retentionBars(data *snapshot.Snapshot, r retained, color string, world *retained) *chart {
	var bars []bar
	for i, n := range r.stayed {
		name := strconv.Itoa(retentionYears[i]) + " years later"
		if retentionYears[i] == 1 {
			name = "1 year later"
		}
		text := percent(r.share(i), n)
		b := bar{Name: name, Value: r.share(i), Text: text,
			Tip: []string{"of people", formatCount(n) + " people"}, Row: []string{formatCount(n)}}
		if world != nil {
			all := percent(world.share(i), world.stayed[i])
			b.Tip, b.Row = append(b.Tip, all+" in the world"), append(b.Row, all)
		}
		bars = append(bars, b)
	}
	c := percentChart("Who keeps competing?", fmt.Sprintf("Of the %s competitors who made their debut from %d to %d, the share who returned after at least the number of years shown.",
		formatCount(r.people), firstRetentionStart, lastRetentionStart(data)), color, bars)
	c.Head = []string{"Since the first competition", "Share", "People"}
	if world != nil {
		c.Head = append(c.Head, "World")
	}
	return c
}

func levelShares(data *snapshot.Snapshot, cube int) (*chart, error) {
	kind, err := usualKind(data, cube)
	if err != nil {
		return nil, err
	}
	ranking, err := data.Ranking(cube, kind, 0)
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
			if int(data.Values(kind)[result]) < limit*100 {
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
			Tip: []string{"of people", formatCount(n) + " people"},
			Row: []string{formatCount(n)},
		})
	}
	c := percentChart("How you compare", fmt.Sprintf("Of the %s competitors with a valid %s %s, the share whose all-time best is faster than each threshold, in seconds.",
		formatCount(total), data.Events[cube].Name, kindName(kind)), "orange", bars)
	c.Head = []string{"Time in seconds", "Share", "People"}
	return c, nil
}

func largest(counts []int) []int {
	order := make([]int, len(counts))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return descending(counts[a], counts[b]) })
	order = order[:min(len(order), maxBars)]
	return slices.DeleteFunc(order, func(i int) bool { return counts[i] == 0 })
}

func descending[T cmp.Ordered](a, b T) int { return cmp.Compare(b, a) }

func personBars(data *snapshot.Snapshot, counts []int, things string) []bar {
	var bars []bar
	for _, p := range largest(counts) {
		country := data.Countries[data.PersonCountry[p]].Name
		b := inCountry(data, int(data.PersonCountry[p]), countBar(data.PersonName.At(p), counts[p], things))
		b.Tip, b.Row, b.Path = append(b.Tip, country), []string{country}, profile(data, p)
		bars = append(bars, b)
	}
	return bars
}

func personLegend(data *snapshot.Snapshot, counts []int) []legend {
	var countries []int
	for _, p := range largest(counts) {
		countries = append(countries, int(data.PersonCountry[p]))
	}
	return continentLegend(data, countries)
}

func profile(data *snapshot.Snapshot, person int) string {
	return "https://www.worldcubeassociation.org/persons/" + string(data.PersonID[person][:])
}

func percent(share float64, count int) string {
	if count > 0 && share < 0.05 {
		return "<0.1%"
	}
	return fmt.Sprintf("%.1f%%", share)
}

func growthBar(name string, growth float64, before int, when string, after int, since string) bar {
	text := fmt.Sprintf("+%.0f%%", growth)
	return bar{Name: name, Value: growth, Text: text,
		Tip: []string{formatCount(after) + " " + since, formatCount(before) + " " + when},
		Row: []string{formatCount(before), formatCount(after)}}
}

func percentChart(title, note, color string, bars []bar) *chart {
	highest := 0.0
	for _, b := range bars {
		highest = max(highest, b.Value)
	}
	c := barChart(title, note, bars, max(1, axisStep(highest)))
	c.Color = color
	return c
}

func countBar(name string, n int, things string) bar {
	return bar{Name: name, Value: float64(n), Text: formatCount(n), Tip: []string{things}}
}

func countChart(title, note, color string, bars []bar) *chart {
	highest := 0.0
	for _, b := range bars {
		highest = max(highest, b.Value)
	}
	c := barChart(title, note, bars, max(1, axisStep(highest)))
	c.Color = color
	return c
}

func unfinishedYear(data *snapshot.Snapshot) string {
	if data.LastYear != data.ExportDate.UTC().Year() {
		return ""
	}
	return fmt.Sprintf(" %d data are year to date.", data.LastYear)
}
