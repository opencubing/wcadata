package web

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// practiceVisits are the competitions, counted from the first one of a person,
// that the practice chart shows. Only people who reached the last one count, so
// that every column is about the same people. Events where few did stop earlier.
var practiceVisits = []int{1, 2, 3, 5, 10, 15, 20, 30}

// finalLimits split 3x3x3 finalists by their average in the first round, in
// centiseconds. Other events are split in four equal groups.
var finalLimits = []int{700, 800, 900, 1000, 1200, 1500, 2000}

// minSample is how many people, or finals, a chart needs to say something.
const minSample = 100

// practice shows how the average of people changes with each competition.
func practice(data *snapshot.Snapshot, event int) *chart {
	from, to := data.EventResults(event)
	people := len(data.PersonID)
	// Results are sorted by competition, so the rounds of one come together.
	// visit calls fn with each average and how many competitions its person
	// has had an average in, with this one.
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
	places := practiceVisits
	for ; len(places) > 4; places = places[:len(places)-1] {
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
	best := make([]map[uint32]int32, len(places)) // of each person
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
	var bars []bar
	for i, m := range medians {
		name, text := ordinal(places[i]), s.text(s.value(m))
		bars = append(bars, bar{Name: name, Value: s.value(m), Text: text, Tip: []string{text + s.suffix(), name + " competition"}})
	}
	c := barChart("How much does practice help?",
		fmt.Sprintf("Median %s average, in %s, at each competition of the %s people who went to %d or more. Lower is better.",
			data.Events[event].Name, s.name, formatCount(len(best[0])), places[len(places)-1]),
		bars, s.step(s.value(slowest)), s.axis)
	c.Color = "green"
	c.Head = []string{"Competition", "Median average"}
	return c
}

// worldRecords counts those that each person set.
func worldRecords(data *snapshot.Snapshot) *chart {
	records := make([]int, len(data.PersonID))
	for i, f := range data.ResultFlags {
		if f&snapshot.SingleRecord != 0 {
			records[data.ResultPerson[i]]++
		}
		if f&snapshot.AverageRecord != 0 {
			records[data.ResultPerson[i]]++
		}
	}
	bars := personBars(data, records, "world records")
	if len(bars) == 0 {
		return nil
	}
	c := countChart("Who has broken the most world records?", "World records of each person, with singles and averages of all events.", "green", bars)
	c.Head = []string{"Person", "World records", "Country"}
	return c
}

// slowerFinals shows how many finalists do worse in the final than in the first
// round of the same competition.
func slowerFinals(data *snapshot.Snapshot, event int) *chart {
	type pair struct{ first, final int32 }
	var pairs []pair
	first := make([]int32, len(data.PersonID))
	in := make([]uint32, len(data.PersonID)) // competition of first, plus one
	from, to := data.EventResults(event)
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
	limit := func(i int) string { return s.axis(s.value(float64(limits[i]))) }
	suffix := strings.Replace(s.suffix(), " seconds", " s", 1)
	var bars []bar
	for i, n := range finals {
		if n == 0 {
			continue
		}
		var name string
		switch i {
		case 0:
			name = "Under " + limit(0) + suffix
		case len(limits):
			name = limit(i-1) + suffix + " or more"
		default:
			name = limit(i-1) + " to " + limit(i) + suffix
		}
		share := 100 * float64(slower[i]) / float64(n)
		text := percent(share, slower[i])
		bars = append(bars, bar{
			Name: name, Value: share, Text: text,
			Tip: []string{text + " worse", formatCount(slower[i]) + " finals", "of " + formatCount(n)},
			Row: []string{formatCount(slower[i]), formatCount(n)},
		})
	}
	title := "Is the final slower than the first round?"
	if data.Events[event].Format != "time" {
		title = "Is the final worse than the first round?"
	}
	c := percentChart(title,
		fmt.Sprintf("Share of finalists whose %s average got worse in the final, grouped by their first round.", data.Events[event].Name), "green", bars)
	c.Head = []string{"First round", "Share", "Worse", "Finals"}
	return c
}

// ordinal writes the position of one of practiceVisits.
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
