package web

import (
	"cmp"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"sort"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const minYearField = 100

// Every year is compared with the bests of that same year, so the line does not fall only because everyone gets faster.
func (p *profileIndex) yearlyStanding(event int, kind snapshot.Kind, visits []profileVisit, l locale) *chart {
	if len(visits) < 2 {
		return nil
	}
	data := p.data
	first, last := int(visits[0].date/10000), int(visits[len(visits)-1].date/10000)
	if first == last {
		return nil
	}
	best := make([]int32, last-first+1)
	for _, v := range visits {
		i := int(v.date/10000) - first
		best[i] = bestResult(best[i], v.result)
	}
	shares, beaten, field := newSeries("", len(best)), make([]int, len(best)), make([]int, len(best))
	var years []int
	for i, own := range best {
		people := p.fields[event][kind][first+i-data.FirstYear]
		if own == 0 || people < minYearField {
			continue
		}
		ranking, err := data.Ranking(event, kind, first+i)
		if err != nil {
			continue
		}
		years = append(years, i)
		field[i] = people
		beaten[i] = worldBests(ranking, sort.Search(len(ranking.Result), func(j int) bool { return data.Values(kind)[ranking.Result[j]] > own }))
		shares.values[i] = 100 * float64(beaten[i]) / float64(field[i])
	}
	if len(years) < 2 {
		return nil
	}
	text := func(i int) string { return l.percentage(shares.values[i], beaten[i]) }
	c := linesChart("Are they gaining on the field?",
		l.text("Share of the competitors of each year whose best %s that year matched or beat this person's best of the same year. Lower is better. Years with fewer than %d competitors, or without a valid result, are left out.", l.text(kindName(kind)), minYearField)+l.unfinishedYear(data),
		"blue", yearNames(first, len(best)), []series{shares}, scale{
			text: func(v float64) string { return l.percentText(percent(v, int(math.Ceil(v)))) },
			axis: func(v float64) string { return l.percentText(fmt.Sprintf("%g%%", v)) },
			step: axisStep,
		}, analysisWidth, wideHeight, false)
	c.Wide, c.ID, c.Name = true, "yearly-standing", "yearly-"+data.Events[event].ID
	c.Head = l.labels("Year", "Share", "Matched or beat it", "Competitors")
	for i := range best {
		c.Rows[i] = []string{strconv.Itoa(first + i), "none", "none", "none"}
	}
	c.yearLabels(first)
	for _, i := range years {
		year := strconv.Itoa(first + i)
		c.Rows[i] = []string{year, percent(shares.values[i], beaten[i]), formatCount(beaten[i]), formatCount(field[i])}
		c.Bands[i].Focus = true
		c.setTip(i, c.Top, 0, year, text(i), l.text("%s of %s people", l.count(beaten[i]), l.count(field[i])))
	}
	from, to := years[0], years[len(years)-1]
	c.Observation = l.text("In %d, %s of that year's competitors matched or beat their best; in %d, %s.", first+from, text(from), first+to, text(to))
	return c
}

// yearLabels names the ends and the years that are multiples of five.
func (c *chart) yearLabels(first int) {
	last := first + len(c.Bands) - 1
	for i, b := range c.Bands {
		if year := first + i; year == first || year == last || year%5 == 0 && year-first >= 2 && last-year >= 2 {
			c.Labels = append(c.Labels, label{b.Middle, c.Bottom + 16, strconv.Itoa(year)})
		}
	}
}

// worldBests counts each person once among the first entries.
func worldBests(r snapshot.Ranking, entries int) int {
	n := 0
	for i := range entries {
		if r.WorldBest(i) {
			n++
		}
	}
	return n
}

// eventGrid counts the competitions of each event in each year.
func (p *profileIndex) eventGrid(rows []uint32, l locale) *chart {
	data := p.data
	type entry struct {
		event, first int // first is a competition
		counts       map[int]int
	}
	var entries []entry
	event, competition := 0, -1
	start, end := math.MaxInt, 0
	// Rows are sorted by event and then by competition.
	for _, r := range rows {
		for r >= data.EventStart[event+1] {
			event++
		}
		c := int(data.ResultCompetition[r])
		if len(entries) == 0 || entries[len(entries)-1].event != event {
			entries = append(entries, entry{event, c, map[int]int{}})
		} else if c == competition {
			continue
		}
		competition = c
		year := int(data.CompetitionDate[c] / 10000)
		entries[len(entries)-1].counts[year]++
		start, end = min(start, year), max(end, year)
	}
	if len(entries) < 2 || start == end {
		return nil
	}
	slices.SortStableFunc(entries, func(a, b entry) int { return cmp.Compare(a.first, b.first) })
	c := &chart{Title: "When did they take up each event?", Color: "blue", Wide: true, ID: "events-by-year", Name: "events",
		Note: l.text("Number of competitions with an entry in each event, by year, even without a valid result. The events are in the order in which this person first entered them.") + l.unfinishedYear(data),
		Head: l.labels("Event")}
	for year := start; year <= end; year++ {
		c.Head = append(c.Head, strconv.Itoa(year))
		c.HeatHeaders = append(c.HeatHeaders, heatHeading{Name: strconv.Itoa(year)})
	}
	for _, e := range entries {
		name := l.text(shortEvent(data.Events[e.event]))
		row, cells := []string{name}, make([]heatCell, 0, end-start+1)
		for year := start; year <= end; year++ {
			n := e.counts[year]
			cell := heatCell{Tone: noTone}
			if n > 0 {
				// One tone for 1, 2 to 3, 4 to 7, and more.
				cell = heatCell{l.count(n), fmt.Sprintf("%s, %d: %s", name, year, l.text("%s competitions", l.count(n))), min(4, bits.Len(uint(n)))}
			}
			row, cells = append(row, strconv.Itoa(n)), append(cells, cell)
		}
		c.Heat, c.Rows = append(c.Heat, cells), append(c.Rows, row)
	}
	return c
}
