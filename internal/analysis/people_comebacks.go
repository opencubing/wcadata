package analysis

import (
	"math"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Seconds, for 3x3x3.
var comebackLimits = []int{10, 12, 15, 20, 30}

const breakLength = 2 // years

// Compared with the last competition and not with the best ever, which most visits are slower than anyway.
func comebacks(data *snapshot.Snapshot, event int) *chart.Chart {
	type career struct {
		competition  uint32
		last, before int32 // best averages of the last competition and of the one before the break
		returned     uint32
		after        int32
	}
	careers := make([]career, len(data.PersonID))
	from, to := data.EventResults(event)
	// Results are sorted by competition, and competitions by date.
	for r := from; r < to; r++ {
		average, competition := data.ResultAverage[r], data.ResultCompetition[r]
		if average <= 0 {
			continue
		}
		c := &careers[data.ResultPerson[r]]
		switch {
		case c.after > 0:
			if c.returned == competition {
				c.after = min(c.after, average)
			}
		case c.last == 0:
			c.competition, c.last = competition, average
		case c.competition == competition:
			c.last = min(c.last, average)
		case data.CompetitionDate[competition] >= data.CompetitionDate[c.competition]+breakLength*yearInDate:
			c.before, c.returned, c.after = c.last, competition, average
		default:
			c.competition, c.last = competition, average
		}
	}
	changes := make([][]float64, len(comebackLimits)+1)
	slower, people := make([]int, len(changes)), 0
	for _, c := range careers {
		if c.after == 0 {
			continue
		}
		i := groupOf(c.before, comebackLimits)
		changes[i] = append(changes[i], 100*(float64(c.after)/float64(c.before)-1))
		if c.after > c.before {
			slower[i]++
		}
		people++
	}
	var groups []chart.Spread
	var limits, slowerIn []int
	low, high := 0.0, 0.0
	for i, values := range changes {
		if len(values) < minSample {
			continue
		}
		g := chart.Summarize("", "", values)
		groups, limits, slowerIn = append(groups, g), append(limits, i), append(slowerIn, slower[i])
		low, high = min(low, g.Low), max(high, g.High)
	}
	if len(groups) < 2 {
		return nil
	}
	step := max(1, chart.AxisStep(high-low))
	low, high = math.Floor(low/step)*step, math.Ceil(high/step)*step
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		named := slices.Clone(groups)
		for i := range named {
			named[i].Name = secondsGroup(l, comebackLimits, limits[i])
		}
		c := chart.Spreads(l, "Do people get rusty after two years away?",
			l.Text("Change in average between the last competition before a break and the first one after it, for the %s people who went at least two years without a 3x3 average and came back. Groups are by the average before the break. The dot is the median and the line covers the middle half; right of zero means slower. Only the first break of each person counts, and those who never returned are not here.", l.Count(people)),
			"green", named, low, high, step, changeAxis(l), "%s people")
		c.XName = "Change in average time"
		c.Head = l.Labels("Average before the break", "25th percentile", "Median time change", "75th percentile", "People", "Came back slower")
		share := func(i int) float64 { return 100 * float64(slowerIn[i]) / float64(groups[i].Count) }
		for i := range groups {
			c.Rows[i] = append(c.Rows[i], locale.Percent(share(i), slowerIn[i]))
		}
		last := len(groups) - 1
		c.Observation = l.Text("Came back slower: %s of the group \"%s\" and %s of the group \"%s\".",
			l.Percentage(share(0), slowerIn[0]), named[0].Name, l.Percentage(share(last), slowerIn[last]), named[last].Name)
		return c
	})
}
