package analysis

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Only people who reached the last one count, so every column is about the same people.
var practiceVisits = []int{1, 2, 3, 5, 10, 15, 20, 30}

// Centiseconds, for 3x3x3. Other events are split in four equal groups.
var finalLimits = []int{700, 800, 900, 1000, 1200, 1500, 2000}

const minSample = 100

// The limits are the last number of competitions of each group but the last.
var (
	competitionGroups = []string{"1", "2", "3-5", "6-10", "11-25", "26-50", "51+"}
	competitionLimits = []int{1, 2, 5, 10, 25, 50}
)

func careerCompetitions(competitions []int) *chart.Chart {
	return careerColumns("How many competitions do people go to?", func(l locale.Locale) string {
		return l.Text("Competitors grouped by the number of distinct competitions in their careers. A competition counts even if none of their attempts produced a valid result.")
	},
		"Competitions", competitionGroups, competitionLimits, competitions)
}

func careerEvents(data *snapshot.Snapshot) *chart.Chart {
	counts, last := make([]int, len(data.PersonID)), make([]int, len(data.PersonID))
	for e := range data.Events {
		from, to := data.EventResults(e)
		for i, p := range data.ResultPerson[from:to] {
			if data.ResultSingle[from+i] > 0 && last[p] != e+1 {
				counts[p]++
				last[p] = e + 1
			}
		}
	}
	without := 0
	for _, n := range counts {
		if n == 0 {
			without++
		}
	}
	return careerColumns("How many events do people try?", func(l locale.Locale) string {
		note := l.Text("Career breadth measured by the number of distinct events in which each competitor recorded a valid single.")
		if without > 0 {
			note += " " + l.Text("People with no valid single are not shown (%s).", l.Count(without))
		}
		return note
	},
		"Events", []string{"1", "2", "3", "4", "5", "6-10", "11+"}, []int{1, 2, 3, 4, 5, 10}, counts)
}

func careerColumns(title string, note func(locale.Locale) string, unit string, names []string, limits, counts []int) *chart.Chart {
	groups := make([]int, len(names))
	people := 0
	for _, n := range counts {
		if n == 0 {
			continue
		}
		group := 0
		for group < len(limits) && n > limits[group] {
			group++
		}
		groups[group]++
		people++
	}
	if people == 0 {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for i, n := range groups {
			bars = append(bars, chart.Bar{Name: names[i], Value: float64(n), Text: l.Count(n), Tip: []string{l.Text("people")}})
		}
		c := countChart(title, note(l), "green", bars)
		c.Head = l.Labels(unit, "People")
		chart.HorizontalColumns(c)
		for i, n := range groups {
			c.Bands[i].Text = l.Text("%s %s people", l.Text(unit), c.Bands[i].Text)
			c.Rows[i][1] = locale.FormatCount(n)
		}
		return c
	})
}

func practice(data *snapshot.Snapshot, event int) *chart.Chart {
	from, to := data.EventResults(event)
	return practicePeriod(data, event, from, to, practiceVisits, 4)
}

func practicePeriod(data *snapshot.Snapshot, event, from, to int, places []int, minVisits int) *chart.Chart {
	people := len(data.PersonID)
	// Results are sorted by competition, so the rounds of one come together.
	visit := func(fn func(person uint32, visits int, average int32)) {
		visits, last := make([]int, people), make([]uint32, people) // last competition, plus one
		for r := from; r < to; r++ {
			if data.ResultAverage[r] <= 0 {
				continue
			}
			p, c := data.ResultPerson[r], data.ResultCompetition[r]+1
			if last[p] != c {
				last[p] = c
				visits[p]++
			}
			fn(p, visits[p], data.ResultAverage[r])
		}
	}
	total := make([]int, people)
	visit(func(p uint32, visits int, _ int32) { total[p] = visits })
	for ; len(places) > minVisits; places = places[:len(places)-1] {
		reached := 0
		for _, n := range total {
			if n >= places[len(places)-1] {
				reached++
			}
		}
		if reached >= minSample {
			break
		}
	}
	best := make([]map[uint32]int32, len(places))
	for i := range best {
		best[i] = map[uint32]int32{}
	}
	visit(func(p uint32, visits int, average int32) {
		i := slices.Index(places, visits)
		if i < 0 || total[p] < places[len(places)-1] {
			return
		}
		if old, ok := best[i][p]; !ok || average < old {
			best[i][p] = average
		}
	})
	if len(best[0]) < minSample {
		return nil
	}
	medians := make([]float64, len(places))
	for i, averages := range best {
		values := slices.Sorted(maps.Values(averages))
		medians[i] = float64(values[(len(values)-1)/2]+values[len(values)/2]) / 2
	}
	slowest := slices.Max(medians)
	s := scaleOf(data.Events[event], snapshot.Average, slowest)
	e, sampleSize := data.Events[event], len(best[0])
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for i, m := range medians {
			place := places[i]
			name := l.Text(ordinal(place))
			bars = append(bars, chart.Bar{Name: name, Value: s.Value(m), Text: l.Decimal(s.Text(s.Value(m))),
				Tip: []string{l.Text("median average"), l.Text("at the %s competition", name)}})
		}
		c := chart.Bars("How do results change with competition experience?",
			l.Text("Median of each person's best %s average at each visit, in %s. The same %s competitors completed a valid average at %d or more competitions. This group does not represent everyone who starts competing.",
				EventInSentence(l, e), l.Text(s.Name), l.Count(sampleSize), places[len(places)-1]),
			bars, s.Step(s.Value(slowest)))
		c.Color = "green"
		c.Head = l.Labels("Competition", "Median average")
		c.Observation = l.Text("For this group, the median average was %s at the first qualifying competition and %s at the %s, in %s. This measures competition experience, not time spent training.",
			bars[0].Text, bars[len(bars)-1].Text, bars[len(bars)-1].Name, l.Text(s.Name))
		for i, m := range medians {
			c.Rows[i][1] = s.Text(s.Value(m))
		}
		return c
	})
}

func worldRecords(data *snapshot.Snapshot) *chart.Chart {
	records := make([]int, len(data.PersonID))
	for i, f := range data.ResultFlags {
		if f&snapshot.SingleRecord != 0 {
			records[data.ResultPerson[i]]++
		}
		if f&snapshot.AverageRecord != 0 {
			records[data.ResultPerson[i]]++
		}
	}
	return careerLeaders(data, records, "Who has broken the most world records?",
		"World-record results credited to each competitor across events, counting singles and averages separately.", "World records", "world records", "")
}

func slowerFinals(data *snapshot.Snapshot, event int) *chart.Chart {
	from, to := data.EventResults(event)
	return finalsPeriod(data, event, from, to)
}

func finalsPeriod(data *snapshot.Snapshot, event, from, to int) *chart.Chart {
	type pair struct{ first, final int32 }
	var pairs []pair
	first := make([]int32, len(data.PersonID))
	in := make([]uint32, len(data.PersonID)) // competition of first, plus one
	for start := from; start < to; {
		competition := data.ResultCompetition[start]
		end := start
		// Rounds have no order inside a competition.
		for ; end < to && data.ResultCompetition[end] == competition; end++ {
			if p := data.ResultPerson[end]; data.ResultFlags[end]&snapshot.FirstRound != 0 && data.ResultAverage[end] > 0 {
				first[p], in[p] = data.ResultAverage[end], competition+1
			}
		}
		for r := start; r < end; r++ {
			p, average := data.ResultPerson[r], data.ResultAverage[r]
			if data.ResultFlags[r]&snapshot.FinalRound != 0 && average > 0 && in[p] == competition+1 {
				pairs = append(pairs, pair{first[p], average})
			}
		}
		start = end
	}
	if len(pairs) < minSample {
		return nil
	}
	slices.SortFunc(pairs, func(a, b pair) int { return cmp.Compare(a.first, b.first) })
	limits := finalLimits
	if data.Events[event].ID != "333" {
		limits = nil
		for quarter := 1; quarter < 4; quarter++ {
			// Whole seconds, or whole moves, which are stored the same way.
			limit := (int(pairs[len(pairs)*quarter/4].first) + 50) / 100 * 100
			if len(limits) == 0 || limit > limits[len(limits)-1] {
				limits = append(limits, limit)
			}
		}
	}
	finals, slower := make([]int, len(limits)+1), make([]int, len(limits)+1)
	for _, p := range pairs {
		group := 0
		for group < len(limits) && int(p.first) >= limits[group] {
			group++
		}
		finals[group]++
		if p.final > p.first {
			slower[group]++
		}
	}
	s := scaleOf(data.Events[event], snapshot.Average, float64(limits[len(limits)-1]))
	limit := func(i int) string { return s.Axis(s.Value(float64(limits[i]))) }
	suffix := strings.Replace(s.Suffix(), " seconds", " s", 1)
	title := "Is the final slower than the first round?"
	e := data.Events[event]
	if e.Format != "time" {
		title = "Is the final worse than the first round?"
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		var shares []string
		for i, n := range finals {
			if n == 0 {
				continue
			}
			unit := suffix
			if s.Name == "moves" {
				unit = " " + l.Text(s.Name)
			}
			var name string
			switch i {
			case 0:
				name = l.Text("Under %s", limit(0)+unit)
			case len(limits):
				name = l.Text("%s or more", limit(i-1)+unit)
			default:
				name = l.Text("%s to %s", limit(i-1), limit(i)+unit)
			}
			share := 100 * float64(slower[i]) / float64(n)
			shares = append(shares, locale.Percent(share, slower[i]))
			bars = append(bars, chart.Bar{
				Name: name, Value: share, Text: l.Percentage(share, slower[i]),
				Tip: []string{l.Text("worse in the final"), l.Text("%s finals", l.Count(slower[i])), l.Text("of %s", l.Count(n))},
				Row: []string{locale.FormatCount(slower[i]), locale.FormatCount(n)},
			})
		}
		c := percentChart(title,
			l.Text("Among finalists with valid %s averages in both rounds, the share whose average was worse in the final. Groups are based on first-round performance.", EventInSentence(l, e)), "green", bars)
		c.Head = l.Labels("First round", "Share", "Worse", "Finals")
		for i, share := range shares {
			c.Rows[i][1] = share
		}
		return c
	})
}

func ordinal(n int) string {
	switch n {
	case 1:
		return "1st"
	case 2:
		return "2nd"
	case 3:
		return "3rd"
	}
	return strconv.Itoa(n) + "th"
}
