package web

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func factBars(id, title, note, color string, head []string, bars []bar) *chart {
	if len(bars) == 0 {
		return nil
	}
	low, high := 0.0, 0.0
	for _, b := range bars {
		low, high = min(low, b.Value), max(high, b.Value)
	}
	c := barChart(title, note, bars, axisStep(high-low))
	c.ID, c.Color, c.Head = id, color, head
	if !slices.ContainsFunc(bars, func(b bar) bool { return len([]rune(b.Name)) > 14 }) {
		horizontalColumns(c)
	} else {
		for i := range c.Bands {
			c.Bands[i].Focus = true
		}
	}
	return c
}

func leadingFacts(bars []bar) []bar {
	sortBars(bars)
	return bars[:min(len(bars), 10)]
}

func shareBar(name string, n, total int) bar {
	share := 100 * float64(n) / float64(total)
	count, size := formatCount(n), formatCount(total)
	return bar{Name: name, Value: share, Text: percent(share, n), Row: []string{count, size}, Tip: []string{count + " of " + size}}
}

func signedBar(name string, value float64, unit string, row ...string) bar {
	if math.Abs(value) < .05 {
		value = 0
	}
	return bar{Name: name, Value: value, Text: fmt.Sprintf("%+.1f%s", value, unit), Row: row}
}

func medianChange(values []float64) float64 {
	slices.Sort(values)
	return (values[(len(values)-1)/2] + values[len(values)/2]) / 2
}

func factEvent(e snapshot.Event) string {
	if name := shortNames[e.ID]; name != "" {
		return name
	}
	return shortEvent(e)
}

func factDate(date uint32) time.Time {
	return time.Date(int(date/10000), time.Month(date/100%100), int(date%100), 0, 0, 0, 0, time.UTC)
}

func landingSpeed(data *snapshot.Snapshot, year int) ([]*chart, error) {
	var thresholds *chart
	var gaps, consistency []bar
	bestSingle := make([]int32, len(data.PersonID))
	for e, event := range data.Events {
		if event.Format != "time" {
			continue
		}
		kind, err := usualKind(data, e)
		if err != nil {
			return nil, err
		}
		values, err := yearResults(data, e, kind, year)
		if err != nil {
			return nil, err
		}
		if len(values) >= minSample {
			if event.ID == "333" {
				thresholds = barrierDistribution(event, kind, values)
				thresholds.ID = "speed-thresholds"
				thresholds.Title = "How rare is a sub-10 average?"
				thresholds.More = &link{Path: "/events/333#barriers", Text: "Explore 3x3x3 time barriers"}
				if year != 0 {
					thresholds.More.Path = fmt.Sprintf("/events/333#barriers-%d", year)
				}
				n, _ := slices.BinarySearch(values, int32(1000))
				if kind == snapshot.Average {
					thresholds.Observation = fmt.Sprintf("%s of %s competitors (%s) averaged under 10 seconds.", formatCount(n), formatCount(len(values)), percent(100*float64(n)/float64(len(values)), n))
				} else {
					thresholds.Title = "How rare are fast 3x3x3 results?"
				}
			}
			elite := values[(len(values)-1)/100]
			median := middleResult(values)
			ratio := median / float64(elite)
			gaps = append(gaps, bar{Name: factEvent(event), Value: ratio, Text: fmt.Sprintf("%.1f times", ratio),
				Row: []string{kindName(kind), fmt.Sprintf("%.2f", median/100), fmt.Sprintf("%.2f", float64(elite)/100), formatCount(len(values))}})
		}
		clear(bestSingle)
		from, to := yearResultRange(data, e, year)
		for r := from; r < to; r++ {
			p, v := data.ResultPerson[r], data.ResultSingle[r]
			if v > 0 && (bestSingle[p] == 0 || v < bestSingle[p]) {
				bestSingle[p] = v
			}
		}
		rank, err := data.Ranking(e, snapshot.Average, year)
		if err != nil {
			return nil, err
		}
		var shares []float64
		for i, r := range rank.Result {
			if single := bestSingle[data.ResultPerson[r]]; single > 0 && rank.WorldBest(i) {
				avg := data.ResultAverage[r]
				shares = append(shares, 100*float64(avg-single)/float64(avg))
			}
		}
		if len(shares) >= minSample {
			consistency = append(consistency, signedBar(factEvent(event), medianChange(shares), "%", formatCount(len(shares))))
		}
	}
	elite := factBars("speed-elite-gap", "Where is the gap to the fastest 1% widest?",
		"Median personal best divided by the time needed to reach the fastest 1%. Each event uses either averages or singles throughout. Includes timed events with at least 100 competitors.", "blue",
		[]string{"Event", "Ratio", "Result type", "Median seconds", "Fastest 1% cutoff seconds", "Competitors"}, leadingFacts(gaps))
	if elite != nil {
		elite.Observation = fmt.Sprintf("In %s, the median best took %s as long as the fastest 1%% cutoff.", gaps[0].Name, gaps[0].Text)
	}
	singles := factBars("speed-single-gap", "Where does one great solve tell the least?",
		"For each competitor, compare their best single with their best average in the same event. Bars show the median percentage by which the single is faster. Includes timed events with at least 100 paired results.", "orange",
		[]string{"Event", "Median single advantage", "Competitors with both results"}, leadingFacts(consistency))
	if singles != nil {
		singles.Observation = fmt.Sprintf("%s has the largest gap shown: a typical competitor's best single was %s faster than their best average.", consistency[0].Name, strings.TrimPrefix(consistency[0].Text, "+"))
	}
	return present(thresholds, elite, singles), nil
}
