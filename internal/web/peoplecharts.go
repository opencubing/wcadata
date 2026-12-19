package web

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// practiceVisits are the competitions, counted from the first one of a person,
// that the practice chart shows. Only people who reached the last one count, so
// that every column is about the same people.
var practiceVisits = []int{1, 2, 3, 5, 10, 15, 20, 30}

// finalLimits split finalists by their average in the first round, in seconds.
var finalLimits = []int{7, 8, 9, 10, 12, 15, 20}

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
	best := make([]map[uint32]int32, len(practiceVisits)) // of each person
	for i := range best {
		best[i] = map[uint32]int32{}
	}
	visit(func(p uint32, visits int, average int32) {
		i := slices.Index(practiceVisits, visits)
		if i < 0 || total[p] < practiceVisits[len(practiceVisits)-1] {
			return
		}
		if old, ok := best[i][p]; !ok || average < old {
			best[i][p] = average
		}
	})
	if len(best[0]) == 0 {
		return nil
	}
	var bars []bar
	highest := 0.0
	for i, averages := range best {
		values := make([]int32, 0, len(averages))
		for _, v := range averages {
			values = append(values, v)
		}
		slices.Sort(values)
		median := float64(values[(len(values)-1)/2]+values[len(values)/2]) / 200
		highest = max(highest, median)
		name := ordinal(practiceVisits[i])
		text := fmt.Sprintf("%.2f", math.Round(median*100)/100)
		bars = append(bars, bar{Name: name, Value: median, Text: text, Tip: []string{text + " seconds", name + " competition"}})
	}
	c := barChart("How much does practice help?",
		fmt.Sprintf("Median %s average, in seconds, at each competition of the %s people who went to %d or more. Lower is better.",
			data.Events[event].Name, formatCount(len(best[0])), practiceVisits[len(practiceVisits)-1]),
		bars, axisStep(highest), func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) })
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
	finals, slower := make([]int, len(finalLimits)+1), make([]int, len(finalLimits)+1)
	first := make([]int32, len(data.PersonID))
	in := make([]uint32, len(data.PersonID)) // competition of first, plus one
	total := 0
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
			if data.ResultFlags[r]&snapshot.FinalRound == 0 || average <= 0 || in[p] != competition+1 {
				continue
			}
			group := 0
			for group < len(finalLimits) && int(first[p]) >= finalLimits[group]*100 {
				group++
			}
			total++
			finals[group]++
			if average > first[p] {
				slower[group]++
			}
		}
		start = end
	}
	if total == 0 {
		return nil
	}
	var bars []bar
	for i, n := range finals {
		if n == 0 {
			continue
		}
		name := fmt.Sprintf("Under %d s", finalLimits[0])
		if i == len(finalLimits) {
			name = fmt.Sprintf("%d s or more", finalLimits[i-1])
		} else if i > 0 {
			name = fmt.Sprintf("%d to %d s", finalLimits[i-1], finalLimits[i])
		}
		share := 100 * float64(slower[i]) / float64(n)
		text := percent(share, slower[i])
		bars = append(bars, bar{
			Name: name, Value: share, Text: text,
			Tip: []string{text + " slower", formatCount(slower[i]) + " finals", "of " + formatCount(n)},
			Row: []string{formatCount(slower[i]), formatCount(n)},
		})
	}
	c := percentChart("Is the final slower than the first round?",
		fmt.Sprintf("Share of finalists whose %s average got worse in the final, grouped by their first round.", data.Events[event].Name), "green", bars)
	c.Head = []string{"First round", "Share", "Slower", "Finals"}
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
