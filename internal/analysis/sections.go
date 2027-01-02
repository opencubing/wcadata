// Package analysis works out what each page shows: its charts, its findings and the facts about a person.
package analysis

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type Section struct {
	Icon           string
	Path, Name     string
	Heading, Intro string
	Pills          []Link
	Cards          []*chart.Chart
	Charts         []*chart.Chart
	Index          []Group
	More           *Link
	Introduction   func(locale.Locale) (string, string)
}

const LevelPath = "/level"

const ComparePath = LevelPath + "/333"

const CompareName = "Compare results"

// Seconds.
var levelLimits = []int{6, 8, 10, 12, 15, 20, 25, 30, 40, 60}

var retentionYears = []int{1, 2, 3, 4, 5, 7}

// lead may be nil.
func BuildSections(data *snapshot.Snapshot, lead *Fastest, uses []eventUse, competitions, sizes []int) ([]*Section, error) {
	popular, err := popularEvents(data)
	if err != nil {
		return nil, err
	}
	events := &Section{Path: "/events", Name: "Events", Heading: "Speedcubing by event",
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
	age, err := topAge(data, uses)
	if err != nil {
		return nil, err
	}
	events.add("top-age", "Age of the top 100", age)
	closest, err := closestFinals(data)
	if err != nil {
		return nil, err
	}
	events.add("closest-finals", "Closest finals", closest)
	together, err := eventTogether(data, uses)
	if err != nil {
		return nil, err
	}
	if popular != nil && together != nil {
		popular.More = &chart.Link{Path: "#together", Text: "See which events go together"}
	}
	events.add("together", "Events together", together)
	if cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" }); cube >= 0 {
		worth, err := levelInOtherEvents(data, cube, uses)
		if err != nil {
			return nil, err
		}
		events.add("level-map", "Your level in other events", worth)
	}
	events.add("failed", "Most failed", failedRounds(data, uses))
	events.Charts = append(events.Charts, Present(debutEvents)...)
	events.add("first-entry", "First time in an event", eventEntry(data, uses))
	events.Charts = append(events.Charts, eventSolves(data, allSolveEvents)...)

	countries := &Section{Path: "/countries", Name: "Countries", Heading: "Speedcubing by country",
		Intro: "Compare competitive depth, participation and retention across countries."}
	if lead != nil {
		c := *lead.Chart
		c.Title = "Which countries are the fastest?"
		c.More = &chart.Link{Path: lead.Path, Text: "See all events"}
		countries.add("fastest", "Fastest countries", &c)
		if lead.WCAEvent.ID == "333" {
			var target *chart.ScatterTarget
			if lead.Kind == snapshot.Average && lead.Group == 100 {
				target = &chart.ScatterTarget{MinPeople: 5000, MaxSeconds: 8, Label: "5,000+ competitors and a sub-8 s median"}
			}
			size := CountryScatter(data, lead, target)
			if size != nil && lead.Kind == snapshot.Average {
				highlightCountryDepth(data, lead, size)
			}
			countries.add("size", "People and speed", size)
		}
	}
	people := &Section{Path: "/people", Name: "People", Heading: "Speedcubing competitor statistics",
		Intro: "See how often speedcubers compete, how many events they enter, and how their results change with competition experience."}
	times := careerCompetitions(competitions)
	people.add("times", "Competitions per person", times)
	people.add("events", "Events per person", careerEvents(data))
	level := &Section{Path: ComparePath, Name: CompareName,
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
		countries.add("winning", "Winning average", hardestCountries(data, cube))
		practiceChart := practice(data, cube)
		people.add("practice", "Practice", practiceChart)
		people.add("debut-level", "After two years", debutProgress(data, cube))
		if times != nil && practiceChart != nil {
			times.More = &chart.Link{Path: "#practice", Text: "Compare results across competition visits"}
		}
		bests, err := personalBests(data, cube)
		if err != nil {
			return nil, err
		}
		people.add("personal-bests", "Personal bests", bests)
		people.add("comebacks", "Back after two years", comebacks(data, cube))
		people.add("best-timing", "When the best comes", bestTiming(data, cube))
		people.add("breaking", "Breaking barriers", breakingBarriers(data, cube))
		people.add("reaching-final", "Getting into the final", reachingFinal(data, cube))
		people.add("finals", "Finals", slowerFinals(data, cube))
		level.add("compare", "How you compare", shares)
		level.Introduction = func(l locale.Locale) (string, string) {
			return l.Text("How good is your %s result?", l.Text(ShortEvent(data.Events[cube]))), l.Text(level.Intro)
		}
		level.Heading, _ = level.Introduction(locale.Locale{Tag: "en"})
	}
	people.add("podiums", "Podiums", podiumFinishers(data, competitions))
	people.add("competitions", "Most competitions", mostCompetitions(data, competitions))
	people.add("records", "World records", worldRecords(data))
	people.add("dnfs", "DNF volume", careerDNFs(data))
	people.Charts = append(people.Charts, Present(debutReturn)...)
	people.add("return-timing", "When newcomers return", returnTiming)
	countries.add("growing", "Growing", growingCountries(data))
	countries.add("staying", "Who keeps competing", stayingCountries(data))
	countries.add("standout-events", "Standout events", countryFavorites(data))
	countries.add("abroad", "Competing abroad", competingAbroad(data, sizes))
	countries.Charts = append(countries.Charts, Present(calendarBalance(data, sizes))...)

	trends := &Section{Path: "/trends", Name: "Trends", Heading: "Speedcubing competition trends",
		Intro: "See how many WCA competitions are held each year, how many speedcubers are new or returning, and how far the sport has spread."}
	competitors, staying := competitorStack(data), retention(data)
	if competitors != nil && staying != nil {
		competitors.More = &chart.Link{Path: "#staying", Text: "See who keeps competing"}
	}
	trends.add("competitors", "Competitors", competitors)
	trends.add("experience", "Experience", fieldExperience(data))
	trends.add("staying", "Who keeps competing", staying)
	held, size, months, reach := competitionTrends(data, sizes)
	if held != nil && size != nil {
		held.More = &chart.Link{Path: "#size", Text: "See how big competitions are"}
	}
	trends.add("held", "Competitions held", held)
	trends.add("size", "Competition size", size)
	trends.add("first-timers", "First-timers", firstTimers(data, sizes))
	trends.add("events-held", "Events per competition", eventsPerCompetition(data))
	trends.add("months", "By month", months)
	trends.add("seasonality", "Calendar by continent", calendarSeasonality(data, sizes))
	trends.add("reach", "Countries competing", reach)
	trends.add("gender", "Women competing", genderTrend(data))
	trends.Charts = append(trends.Charts, Present(visitsPerPerson(data, sizes))...)

	continents, err := buildContinents(data, uses, sizes)
	if err != nil {
		return nil, err
	}
	if len(continents.Charts) > 0 {
		countries.More = &Link{Path: ContinentsPath, Text: "Compare the continents"}
	}

	all := []*Section{events, countries, continents, people, trends, level}
	return slices.DeleteFunc(all, func(s *Section) bool { return len(s.Charts) == 0 }), nil
}

func (s *Section) NameCharts() {
	for _, c := range slices.Concat(s.Cards, s.Charts) {
		c.Subject = chart.Subject{Icon: s.Icon, Name: s.Heading}
	}
}

func (s *Section) add(id, name string, c *chart.Chart) {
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

func popularEvents(data *snapshot.Snapshot) (*chart.Chart, error) {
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
	c := chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, e := range events {
			b := countBar(l.Text(e.event.Name), e.people, l.Text("people"))
			b.Icon, b.Text = e.event.ID, l.Count(e.people)
			bars = append(bars, b)
		}
		c := countChart("Which events are the most popular?", l.Text("Number of distinct competitors with a valid single in each event. A person can count in more than one event."), "orange", bars)
		c.Head = l.Labels("Event", "People")
		for i, e := range events {
			c.Rows[i][1] = locale.FormatCount(e.people)
		}
		return c
	})
	return c, nil
}

func ResultsByCompetition(data *snapshot.Snapshot) []uint32 {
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
	return CountAttendance(data, ResultsByCompetition(data))
}

func CountAttendance(data *snapshot.Snapshot, byCompetition []uint32) (visits, sizes []int) {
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

func mostCompetitions(data *snapshot.Snapshot, competitions []int) *chart.Chart {
	return careerLeaders(data, competitions, "Who has competed the most?",
		"All-time totals from official results. Each competition counts once per person with a result entry, regardless of how many events or rounds they entered.",
		"Competitions", "competitions", "%s has competed in %s different competitions.")
}

func careerLeaders(data *snapshot.Snapshot, counts []int, title, note, heading, unit, finding string) *chart.Chart {
	people := largest(counts)
	if len(people) == 0 {
		return nil
	}
	type leader struct {
		chart.Bar
		country snapshot.Country
	}
	var leaders []leader
	var countries []int
	for _, p := range people {
		index := int(data.PersonCountry[p])
		b := inCountry(data, index, countBar(data.PersonName.At(p), counts[p], unit))
		b.Path = profile(data, p)
		leaders = append(leaders, leader{b, data.Countries[index]})
		countries = append(countries, index)
	}
	legend := continentLegend(data, countries)
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		bars := make([]chart.Bar, len(leaders))
		for i, person := range leaders {
			b := person.Bar
			name := l.Region(person.country.ISO2, person.country.Name)
			b.Text, b.Tip, b.Row = l.Count(int(b.Value)), []string{l.Text(unit), name}, []string{name}
			bars[i] = b
		}
		c := countChart(title, l.Text(note), "green", bars)
		c.Head = l.Labels("Person", heading, "Country")
		c.Legend = legend
		for i, b := range bars {
			c.Rows[i][1] = locale.FormatCount(int(b.Value))
		}
		if finding != "" {
			c.Observation = l.Text(finding, bars[0].Name, bars[0].Text)
		}
		return c
	})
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

func newcomerBars(data *snapshot.Snapshot, note, color string, first int, counts []int) *chart.Chart {
	return annualCountChart(data, "How many people start each year?", note, color, yearNames(first, len(counts)), counts, "New people", "new people", false)
}

type retained struct {
	people []int // by retentionYears: those whose debut was that long ago
	stayed []int // by retentionYears
}

func newRetained() retained {
	return retained{make([]int, len(retentionYears)), make([]int, len(retentionYears))}
}

func (r retained) share(i int) float64 { return 100 * float64(r.stayed[i]) / float64(r.people[i]) }

func retainedPeople(data *snapshot.Snapshot) (world retained, countries []retained) {
	world = newRetained()
	countries = make([]retained, len(data.Countries))
	for c := range countries {
		countries[c] = newRetained()
	}
	debut, last := careers(data)
	for p, c := range debut {
		if int(c) == len(data.CompetitionDate) {
			continue
		}
		start, end := data.CompetitionDate[c], data.CompetitionDate[last[p]]
		country := &countries[data.PersonCountry[p]]
		for i, n := range retentionYears {
			if start > yearsAgo(data, n) {
				break
			}
			world.people[i]++
			country.people[i]++
			if end >= start+uint32(n)*10000 {
				world.stayed[i]++
				country.stayed[i]++
			}
		}
	}
	return world, countries
}

func retention(data *snapshot.Snapshot) *chart.Chart {
	world, _ := retainedPeople(data)
	if world.people[0] == 0 {
		return nil
	}
	return retentionBars(world, "blue", nil)
}

// With a world, each bar is compared with it.
func retentionBars(r retained, color string, world *retained) *chart.Chart {
	enough := 1
	if world != nil {
		enough = minSample
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		var shares []string
		for i, years := range retentionYears {
			stayed, people := r.stayed[i], r.people[i]
			if people < enough {
				break
			}
			name := l.Text("%d years later", years)
			if years == 1 {
				name = l.Text("1 year later")
			}
			shares = append(shares, locale.Percent(r.share(i), stayed))
			b := chart.Bar{Name: name, Value: r.share(i), Text: l.Percentage(r.share(i), stayed),
				Tip: []string{l.Text("of people"), l.Text("%s of %s people", l.Count(stayed), l.Count(people))},
				Row: []string{locale.FormatCount(stayed), locale.FormatCount(people)}}
			if world != nil {
				all := locale.Percent(world.share(i), world.stayed[i])
				b.Tip, b.Row = append(b.Tip, l.Text("%s in the world", l.PercentText(all))), append(b.Row, all)
			}
			bars = append(bars, b)
		}
		c := percentChart("Who keeps competing?", l.Text("The share who competed again at least that many years after their debut. Each bar counts everyone whose debut was at least that long ago, so newcomers join as soon as enough time has passed: %s people in the first bar and %s in the last.",
			l.Count(r.people[0]), l.Count(r.people[len(bars)-1])), color, bars)
		c.Head = l.Labels("Since the first competition", "Share", "Competed again", "Started")
		if world != nil {
			c.Head = append(c.Head, l.Text("World"))
		}
		for i, share := range shares {
			c.Rows[i][1] = share
		}
		return c
	})
}

func levelShares(data *snapshot.Snapshot, cube int) (*chart.Chart, error) {
	kind, err := UsualKind(data, cube)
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
	event := data.Events[cube].Name
	build := func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for i, n := range under {
			share := 100 * float64(n) / float64(total)
			bars = append(bars, chart.Bar{
				Name: l.Text("Under %d", levelLimits[i]), Value: share, Text: l.Percentage(share, n),
				Tip: []string{l.Text("of people"), l.Text("%s people", l.Count(n))},
				Row: []string{locale.FormatCount(n)},
			})
		}
		c := percentChart("How you compare", l.Text("Of the %s competitors with a valid %s %s, the share whose all-time best is faster than each threshold, in seconds.",
			l.Count(total), l.Text(event), l.Text(KindName(kind))), "orange", bars)
		c.Head = []string{l.Text("Time in seconds"), l.Text("Share"), l.Text("People")}
		for i, n := range under {
			c.Rows[i][1] = locale.Percent(bars[i].Value, n)
		}
		return c
	}
	c := build(locale.Locale{})
	c.Localized = build
	return c, nil
}

func largest(counts []int) []int {
	order := make([]int, len(counts))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return descending(counts[a], counts[b]) })
	order = order[:min(len(order), MaxBars)]
	return slices.DeleteFunc(order, func(i int) bool { return counts[i] == 0 })
}

func descending[T cmp.Ordered](a, b T) int { return cmp.Compare(b, a) }

func profile(data *snapshot.Snapshot, person int) string {
	return "https://www.worldcubeassociation.org/persons/" + string(data.PersonID[person][:])
}

func growthBar(name string, growth float64, before int, when string, after int, since string) chart.Bar {
	text := fmt.Sprintf("+%.0f%%", growth)
	return chart.Bar{Name: name, Value: growth, Text: text,
		Tip: []string{locale.FormatCount(after) + " " + since, locale.FormatCount(before) + " " + when},
		Row: []string{locale.FormatCount(before), locale.FormatCount(after)}}
}

func percentChart(title, note, color string, bars []chart.Bar) *chart.Chart {
	highest := 0.0
	for _, b := range bars {
		highest = max(highest, b.Value)
	}
	c := chart.Bars(title, note, bars, max(1, chart.AxisStep(highest)))
	c.Color = color
	return c
}

func countBar(name string, n int, things string) chart.Bar {
	return chart.Bar{Name: name, Value: float64(n), Text: locale.FormatCount(n), Tip: []string{things}}
}

func countChart(title, note, color string, bars []chart.Bar) *chart.Chart {
	highest := 0.0
	for _, b := range bars {
		highest = max(highest, b.Value)
	}
	c := chart.Bars(title, note, bars, max(1, chart.AxisStep(highest)))
	c.Color = color
	return c
}

func unfinishedYear(data *snapshot.Snapshot) string {
	return localUnfinishedYear((locale.Locale{Tag: "en"}), data)
}

func localUnfinishedYear(l locale.Locale, data *snapshot.Snapshot) string {
	if data.LastYear != data.ExportDate.UTC().Year() {
		return ""
	}
	return " " + l.Text("%d data are year to date.", data.LastYear)
}
