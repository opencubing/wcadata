package analysis

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// People in the first round: up to the first, up to the second, and more.
var fieldLimits = []int{50, 100}

const (
	finalYears       = 2
	fastestFinalStep = 6 // seconds; everyone under it is one group
	slowestFinalStep = 30
)

// Competitions with a single round are left out, because everyone is in the final.
func reachingFinal(data *snapshot.Snapshot, event int) *chart.Chart {
	const steps = slowestFinalStep - fastestFinalStep + 1
	var entered, reached [3][steps]int
	var competitions [3]int
	yearAgo := yearsAgo(data, finalYears)
	from, to := data.EventResults(event)
	inFinal := make([]uint32, len(data.PersonID)) // competition, plus one
	for start := from; start < to; {
		competition, end, field := data.ResultCompetition[start], start, 0
		hasFinal := false
		for ; end < to && data.ResultCompetition[end] == competition; end++ {
			if data.ResultFlags[end]&snapshot.FinalRound != 0 {
				inFinal[data.ResultPerson[end]] = competition + 1
				hasFinal = true
			}
			if data.ResultFlags[end]&snapshot.FirstRound != 0 {
				field++
			}
		}
		if field > 0 && hasFinal && data.CompetitionDate[competition] > yearAgo {
			size := 0
			for size < len(fieldLimits) && field > fieldLimits[size] {
				size++
			}
			competitions[size]++
			for r := start; r < end; r++ {
				average := data.ResultAverage[r]
				if data.ResultFlags[r]&snapshot.FirstRound == 0 || average <= 0 {
					continue
				}
				step := max(0, int(average)/100-fastestFinalStep+1)
				if step >= steps {
					continue
				}
				entered[size][step]++
				if inFinal[data.ResultPerson[r]] == competition+1 {
					reached[size][step]++
				}
			}
		}
		start = end
	}
	share := func(size, step int) float64 {
		if entered[size][step] < minSample {
			return math.NaN()
		}
		return 100 * float64(reached[size][step]) / float64(entered[size][step])
	}
	all := make([]chart.Series, len(entered))
	for size := range all {
		all[size] = chart.NewSeries("", steps)
		for step := range steps {
			all[size].Values[step] = share(size, step)
		}
		if !slices.ContainsFunc(all[size].Values, func(v float64) bool { return !math.IsNaN(v) }) {
			return nil
		}
	}
	// The slowest second in which most people still get in.
	even := func(size int) int {
		last := -1
		for step, v := range all[size].Values {
			if v < 50 {
				break
			}
			if v >= 50 {
				last = step
			}
		}
		return last
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		names := make([]string, steps)
		names[0] = l.Text("Under %s", strconv.Itoa(fastestFinalStep)+" s")
		for i := 1; i < steps; i++ {
			second := fastestFinalStep + i - 1
			names[i] = l.Text("%s to %s", strconv.Itoa(second), strconv.Itoa(second+1)+" s")
		}
		lines := make([]chart.Series, len(all))
		for i, s := range all {
			lines[i].Values = s.Values
		}
		lines[0].Name = l.Text("Up to %d people", fieldLimits[0])
		lines[1].Name = l.Text("%d to %d people", fieldLimits[0]+1, fieldLimits[1])
		lines[2].Name = l.Text("Over %d people", fieldLimits[1])
		c := chart.SizedLines("What first-round average gets you into a 3x3 final?",
			l.Text("Share of people who reached the final, by their average in the first round, in seconds. Each line is a size of first round. Counts the competitions of the last two years with more than one round: %s small, %s medium and %s large. Points with fewer than %d averages are left out, and this describes past results, not anyone's chances.",
				l.Count(competitions[0]), l.Count(competitions[1]), l.Count(competitions[2]), minSample),
			"blue", names, lines, chart.Scale{
				Text: func(v float64) string { return l.PercentText(locale.Percent(v, int(math.Ceil(v)))) },
				Axis: func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", v)) },
				Step: func(float64) float64 { return 25 },
			}, chart.WideWidth, chart.WideHeight, false)
		c.Wide, c.XName = true, "First-round average, in seconds"
		c.Head[0] = l.Text("First round")
		for i := range lines {
			c.Head = append(c.Head, lines[i].Name+" ("+l.Text("averages")+")")
		}
		for step := range c.Rows {
			for size := range all {
				raw := "none"
				if v := share(size, step); !math.IsNaN(v) {
					raw = locale.Percent(v, reached[size][step])
				}
				c.Rows[step][size+1] = raw
				c.Rows[step] = append(c.Rows[step], locale.FormatCount(entered[size][step]))
			}
			if second := fastestFinalStep + step; second%5 == 0 {
				b := c.Bands[step]
				c.Labels = append(c.Labels, chart.Label{X: b.X + b.Width, Y: c.Bottom + 16, Text: strconv.Itoa(second)})
			}
		}
		if small, large := even(0), even(2); small > 0 && large > 0 {
			c.Observation = l.Text("With up to %d people in the first round, at least half of those who averaged up to %s reached the final. With more than %d, it took up to %s.",
				fieldLimits[0], strconv.Itoa(fastestFinalStep+small)+" s", fieldLimits[1], strconv.Itoa(fastestFinalStep+large)+" s")
		}
		return c
	})
}
