package analysis

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const ContinentsPath = "/countries/continents"

func buildContinents(data *snapshot.Snapshot, uses []eventUse, sizes []int) (*Section, error) {
	s := &Section{Path: ContinentsPath, Name: "Countries", Heading: "Speedcubing by continent",
		Intro: "See how the continents compare in competitors, competitions, speed, events and how long people keep competing."}
	s.add("competitors", "Competitors", continentCompetitors(data))
	s.add("growing", "Growing", growingContinents(data))
	s.add("held", "Competitions held", continentCompetitions(data, sizes))
	if cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" }); cube >= 0 {
		speed, err := continentSpeed(data, cube)
		if err != nil {
			return nil, err
		}
		s.add("speed", "Speed", speed)
		level, err := continentLevel(data, cube)
		if err != nil {
			return nil, err
		}
		s.add("level", "Level", level)
	}
	events, err := continentEvents(data, uses)
	if err != nil {
		return nil, err
	}
	s.add("events", "Events people compete in", events)
	s.add("staying", "Who keeps competing", stayingContinents(data))
	return s, nil
}

func personContinent(data *snapshot.Snapshot, person int) int {
	return data.Countries[data.PersonCountry[person]].Continent
}

func continentCompetitors(data *snapshot.Snapshot) *chart.Chart {
	first, years := chartYears(data)
	counts := make([][]int, len(data.Continents))
	for i := range counts {
		counts[i] = make([]int, len(years))
	}
	for p, competed := range peopleByYear(data, 0, len(data.ResultPerson), first) {
		addYears(counts[personContinent(data, p)], competed)
	}
	return continentStack(data, "How many people compete on each continent?",
		"Distinct competitors per year, split by the continent of the country they represent today.", "Total people", first, years, counts)
}

func continentCompetitions(data *snapshot.Snapshot, sizes []int) *chart.Chart {
	first, years := chartYears(data)
	counts := make([][]int, len(data.Continents))
	for i := range counts {
		counts[i] = make([]int, len(years))
	}
	for c, host := range data.CompetitionCountry {
		y, continent := int(data.CompetitionDate[c]/10000)-first, data.Countries[host].Continent
		if sizes[c] > 0 && y >= 0 && y < len(years) && data.Continents[continent].Name != "Multiple Continents" {
			counts[continent][y]++
		}
	}
	return continentStack(data, "Where are competitions held?",
		"Competitions with results per year, split by host continent. The few held on several continents at once are left out.", "Total competitions", first, years, counts)
}

// counts goes by continent and year.
func continentStack(data *snapshot.Snapshot, title, note, total string, first int, years []string, counts [][]int) *chart.Chart {
	var parts []chart.Legend
	groups := make([][]int, len(years))
	for i, continent := range data.Continents {
		if !slices.ContainsFunc(counts[i], func(n int) bool { return n > 0 }) {
			continue
		}
		parts = append(parts, chart.Legend{Color: slug(continent.Name), Name: continent.Name})
		for y, n := range counts[i] {
			groups[y] = append(groups[y], n)
		}
	}
	if len(parts) < 2 {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		return stackYears(data, title, l.Text(note), "mixed", first, years, groups, parts, false, total, l)
	})
}

// Whole years would leave little to compare each January.
func growingContinents(data *snapshot.Snapshot) *chart.Chart {
	year, before := yearsAgo(data, 1), yearsAgo(data, 2)
	var active [2][]bool
	var counts [2][]int
	for i := range active {
		active[i], counts[i] = make([]bool, len(data.PersonID)), make([]int, len(data.Continents))
	}
	for r, p := range data.ResultPerson {
		date, period := data.CompetitionDate[data.ResultCompetition[r]], 0
		if date <= before {
			continue
		}
		if date > year {
			period = 1
		}
		if !active[period][p] {
			active[period][p] = true
			counts[period][personContinent(data, int(p))]++
		}
	}
	var continents []int
	for i := range data.Continents {
		if min(counts[0][i], counts[1][i]) >= minSample {
			continents = append(continents, i)
		}
	}
	if len(continents) < 2 {
		return nil
	}
	growth := func(i int) float64 { return 100 * float64(counts[1][i]-counts[0][i]) / float64(counts[0][i]) }
	slices.SortStableFunc(continents, func(a, b int) int { return descending(growth(a), growth(b)) })
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, i := range continents {
			b := signedBar(l.Text(data.Continents[i].Name), growth(i), "%", locale.FormatCount(counts[0][i]), locale.FormatCount(counts[1][i]))
			b.Color, b.Text = slug(data.Continents[i].Name), l.PercentText(b.Text)
			b.Tip = []string{l.Text("%s in the last 12 months", l.Count(counts[1][i])), l.Text("%s the year before", l.Count(counts[0][i]))}
			bars = append(bars, b)
		}
		c := factBars("growing", "Which continents are growing?",
			l.Text("Change in the number of competitors in the latest 12 months compared with the previous 12. Everyone with a result counts once in each period, and both periods need at least %d competitors.", minSample),
			"mixed", l.Labels("Continent", "Change", "Year before", "Last 12 months"), bars)
		nameContinents(c)
		for i, b := range bars {
			c.Rows[i][1] = fmt.Sprintf("%+.1f%%", b.Value)
		}
		return c
	})
}

// A few bars leave room for whole names, which factBars turns when they are long.
func nameContinents(c *chart.Chart) {
	if c.Names != nil {
		chart.HorizontalColumns(c)
	}
}

func continentSpeed(data *snapshot.Snapshot, event int) (*chart.Chart, error) {
	first, years := chartYears(data)
	all, slowest := make([]chart.Series, len(data.Continents)), 0.0
	for i, continent := range data.Continents {
		all[i] = chart.NewSeries(continent.Name, len(years))
	}
	drawn := make([]int, len(data.Continents))
	for y := range years {
		ranking, err := data.Ranking(event, snapshot.Average, first+y)
		if err != nil {
			return nil, err
		}
		fastest := make([][]int32, len(data.Continents))
		for i, r := range ranking.Result {
			c := data.Countries[data.ResultCountry[r]].Continent
			if ranking.WorldBest(i) && len(fastest[c]) < topPeople {
				fastest[c] = append(fastest[c], data.ResultAverage[r])
			}
		}
		for c, results := range fastest {
			if len(results) == topPeople {
				all[c].Values[y] = middleResult(results)
				slowest = max(slowest, all[c].Values[y])
				drawn[c]++
			}
		}
	}
	var lines []chart.Series
	var parts []chart.Legend
	for i, line := range all {
		if drawn[i] >= 2 {
			lines, parts = append(lines, line), append(parts, chart.Legend{Color: slug(line.Name), Name: line.Name})
		}
	}
	if len(lines) < 2 {
		return nil, nil
	}
	s := scaleOf(data.Events[event], snapshot.Average, slowest)
	for _, line := range lines {
		for i, v := range line.Values {
			line.Values[i] = s.Value(v)
		}
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		c := chart.SizedLines("Which continent has the fastest top 100?",
			l.Text("Median 3x3 average of the 100 fastest competitors of each continent, each year, in seconds. People count for the country they represented in that result. A line needs 100 people with a valid average, so it starts or breaks where there are fewer.")+localUnfinishedYear(l, data),
			"mixed", years, chart.LocalSeries(l, lines), chart.LocalScale(l, s), chart.WideWidth, chart.WideHeight, false)
		c.ColorLines(parts)
		c.LocalizeWideYears(first, l)
		c.SetSeriesRows(lines, s.Text)
		return c
	}), nil
}

func continentLevel(data *snapshot.Snapshot, event int) (*chart.Chart, error) {
	const fast = 10 // seconds
	ranking, err := data.Ranking(event, snapshot.Average, 0)
	if err != nil {
		return nil, err
	}
	type level struct {
		name         string
		results      []int32
		median       float64
		people, fast int
	}
	levels := make([]level, len(data.Continents))
	for i, r := range ranking.Result {
		if ranking.WorldBest(i) {
			c := &levels[personContinent(data, int(data.ResultPerson[r]))]
			c.results = append(c.results, data.ResultAverage[r])
			if data.ResultAverage[r] < fast*100 {
				c.fast++
			}
		}
	}
	slowest := 0.0
	for i := range levels {
		c := &levels[i]
		c.name, c.people = data.Continents[i].Name, len(c.results)
		if c.people >= minSample {
			c.median = middleResult(c.results)
			slowest = max(slowest, c.median)
		}
	}
	levels = slices.DeleteFunc(levels, func(c level) bool { return c.people < minSample })
	if len(levels) < 2 {
		return nil, nil
	}
	slices.SortStableFunc(levels, func(a, b level) int { return cmp.Compare(a.median, b.median) })
	s := scaleOf(data.Events[event], snapshot.Average, slowest)
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, c := range levels {
			share := locale.Percent(100*float64(c.fast)/float64(c.people), c.fast)
			value := s.Value(c.median)
			bars = append(bars, chart.Bar{Name: l.Text(c.name), Color: slug(c.name), Value: value, Text: l.Decimal(s.Text(value)),
				Tip: []string{l.Text("median best average"), l.Text("%s people", l.Count(c.people)), l.Text("%s under 10 seconds", l.PercentText(share))},
				Row: []string{locale.FormatCount(c.people), share}})
		}
		c := factBars("level", "How fast is a typical competitor on each continent?",
			l.Text("Median of everyone's all-time best 3x3 average, in seconds. The fastest continent comes first."),
			"mixed", append(l.Labels("Continent", "Median best average", "People"), l.Text("Under %d", fast)), bars)
		nameContinents(c)
		for i, b := range bars {
			c.Rows[i][1] = s.Text(b.Value)
		}
		return c
	}), nil
}

func continentEvents(data *snapshot.Snapshot, uses []eventUse) (*chart.Chart, error) {
	people := make([]int, len(data.Continents))
	debut, _ := careers(data)
	for p, c := range debut {
		if int(c) < len(data.CompetitionDate) {
			people[personContinent(data, p)]++
		}
	}
	var continents []int
	for i, n := range people {
		if n >= minSample {
			continents = append(continents, i)
		}
	}
	type column struct {
		event  snapshot.Event
		people []int
	}
	var events []column
	for i, e := range data.Events {
		if uses[i].recent == 0 {
			continue
		}
		ranking, err := data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return nil, err
		}
		counts := make([]int, len(data.Continents))
		for j, r := range ranking.Result {
			if ranking.WorldBest(j) {
				counts[personContinent(data, int(data.ResultPerson[r]))]++
			}
		}
		events = append(events, column{e, counts})
	}
	if len(continents) < 2 || len(events) == 0 {
		return nil, nil
	}
	share := func(e column, continent int) float64 {
		return 100 * float64(e.people[continent]) / float64(people[continent])
	}
	var widest column
	var low, high int
	gap := 0.0
	for _, e := range events {
		order := func(a, b int) int { return cmp.Compare(share(e, a), share(e, b)) }
		from, to := slices.MinFunc(continents, order), slices.MaxFunc(continents, order)
		if difference := share(e, to) - share(e, from); difference > gap {
			widest, low, high, gap = e, from, to, difference
		}
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		c := &chart.Chart{Title: "Which events do people enter on each continent?", Color: "orange", Wide: true,
			Note: l.Text("Share of each continent's competitors with a valid single in each active event. Darker cells mean a larger share."),
			Head: l.Labels("Continent")}
		for _, e := range events {
			name := l.Text(ShortEvent(e.event))
			c.Head = append(c.Head, name)
			c.HeatHeaders = append(c.HeatHeaders, chart.HeatHeading{Name: name, Icon: e.event.ID})
		}
		c.Head = append(c.Head, l.Text("People"))
		for _, i := range continents {
			row := []string{l.Text(data.Continents[i].Name)}
			var cells []chart.HeatCell
			for _, e := range events {
				raw := locale.Percent(share(e, i), e.people[i])
				row = append(row, fmt.Sprintf("%s (%s)", raw, locale.FormatCount(e.people[i])))
				cells = append(cells, chart.HeatCell{Text: l.PercentText(raw), Detail: l.Text("%s of %s people", l.Count(e.people[i]), l.Count(people[i])), Tone: min(4, int(share(e, i)/12))})
			}
			c.Heat = append(c.Heat, cells)
			c.Rows = append(c.Rows, append(row, locale.FormatCount(people[i])))
		}
		if gap > 0 {
			c.Observation = l.Text("The widest gap is in %s: %s of competitors in %s have a valid single, compared with %s in %s.", l.Text(ShortEvent(widest.event)),
				l.Percentage(share(widest, high), widest.people[high]), l.Text(data.Continents[high].Name),
				l.Percentage(share(widest, low), widest.people[low]), l.Text(data.Continents[low].Name))
		}
		return c
	}), nil
}

func stayingContinents(data *snapshot.Snapshot) *chart.Chart {
	_, countries := retainedPeople(data)
	people, stayed := make([]int, len(data.Continents)), make([]int, len(data.Continents))
	for i, r := range countries {
		c := data.Countries[i].Continent
		people[c] += r.people[0]
		stayed[c] += r.stayed[0]
	}
	var rows []chart.Bar
	for i, n := range people {
		if n >= minSample {
			b := shareBar(data.Continents[i].Name, stayed[i], n)
			b.Color = slug(b.Name)
			rows = append(rows, b)
		}
	}
	if len(rows) < 2 {
		return nil
	}
	sortBars(rows)
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		bars := slices.Clone(rows)
		for i := range bars {
			b := &bars[i]
			b.Name, b.Text = l.Text(b.Name), l.PercentText(b.Text)
			b.Tip = []string{l.Text("of people"), l.Text("%s of %s people", l.GroupedCount(b.Row[0]), l.GroupedCount(b.Row[1]))}
		}
		c := factBars("staying", "Which continent keeps its competitors?",
			l.Text("Among everyone who made their debut at least one year ago, the share who competed again a year or more after it."),
			"mixed", l.Labels("Continent", "Share", "Competed again", "Started"), bars)
		nameContinents(c)
		for i, row := range rows {
			c.Rows[i][1] = row.Text
		}
		return c
	})
}
