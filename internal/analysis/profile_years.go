package analysis

import (
	"cmp"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"sort"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const minYearField = 100

// Every year is compared with the bests of that same year, so the line does not fall only because everyone gets faster.
func (p *ProfileIndex) yearlyStanding(event int, kind snapshot.Kind, visits []profileVisit, l locale.Locale) *chart.Chart {
	if len(visits) < 2 {
		return nil
	}
	data := p.Data
	first, last := int(visits[0].date/10000), int(visits[len(visits)-1].date/10000)
	if first == last {
		return nil
	}
	best := make([]int32, last-first+1)
	for _, v := range visits {
		i := int(v.date/10000) - first
		best[i] = bestResult(best[i], v.result)
	}
	shares, beaten, field := chart.NewSeries("", len(best)), make([]int, len(best)), make([]int, len(best))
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
		shares.Values[i] = 100 * float64(beaten[i]) / float64(field[i])
	}
	if len(years) < 2 {
		return nil
	}
	text := func(i int) string { return l.Percentage(shares.Values[i], beaten[i]) }
	c := chart.SizedLines("Are they gaining on the field?",
		l.Text("Share of the competitors of each year whose best %s that year matched or beat this person's best of the same year. Lower is better. Years with fewer than %d competitors, or without a valid result, are left out.", l.Text(KindName(kind)), minYearField)+localUnfinishedYear(l, data),
		"blue", yearNames(first, len(best)), []chart.Series{shares}, chart.Scale{
			Text: func(v float64) string { return l.PercentText(locale.Percent(v, int(math.Ceil(v)))) },
			Axis: func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", v)) },
			Step: chart.AxisStep,
		}, chart.WideWidth, chart.WideHeight, false)
	c.Wide, c.ID, c.Name = true, "yearly-standing", "yearly-"+data.Events[event].ID
	c.Head = l.Labels("Year", "Share", "Matched or beat it", "Competitors")
	for i := range best {
		c.Rows[i] = []string{strconv.Itoa(first + i), "none", "none", "none"}
	}
	c.YearLabels(first)
	for _, i := range years {
		year := strconv.Itoa(first + i)
		c.Rows[i] = []string{year, locale.Percent(shares.Values[i], beaten[i]), locale.FormatCount(beaten[i]), locale.FormatCount(field[i])}
		c.Bands[i].Focus = true
		c.SetTip(i, c.Top, 0, year, text(i), l.Text("%s of %s people", l.Count(beaten[i]), l.Count(field[i])))
	}
	from, to := years[0], years[len(years)-1]
	c.Observation = l.Text("In %d, %s of that year's competitors matched or beat their best; in %d, %s.", first+from, text(from), first+to, text(to))
	return c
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
func (p *ProfileIndex) eventGrid(rows []uint32, l locale.Locale) *chart.Chart {
	data := p.Data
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
	c := &chart.Chart{Title: "When did they take up each event?", Color: "blue", Wide: true, ID: "events-by-year", Name: "events",
		Note: l.Text("Number of competitions with an entry in each event, by year, even without a valid result. The events are in the order in which this person first entered them.") + localUnfinishedYear(l, data),
		Head: l.Labels("Event")}
	for year := start; year <= end; year++ {
		c.Head = append(c.Head, strconv.Itoa(year))
		c.HeatHeaders = append(c.HeatHeaders, chart.HeatHeading{Name: strconv.Itoa(year)})
	}
	for _, e := range entries {
		name := l.Text(ShortEvent(data.Events[e.event]))
		row, cells := []string{name}, make([]chart.HeatCell, 0, end-start+1)
		for year := start; year <= end; year++ {
			n := e.counts[year]
			cell := chart.HeatCell{Tone: chart.NoTone}
			if n > 0 {
				// One tone for 1, 2 to 3, 4 to 7, and more.
				cell = chart.HeatCell{Text: l.Count(n), Detail: fmt.Sprintf("%s, %d: %s", name, year, l.Text("%s competitions", l.Count(n))), Tone: min(4, bits.Len(uint(n)))}
			}
			row, cells = append(row, strconv.Itoa(n)), append(cells, cell)
		}
		c.Heat, c.Rows = append(c.Heat, cells), append(c.Rows, row)
	}
	return c
}
