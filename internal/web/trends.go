package web

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func competitionTrends(data *snapshot.Snapshot, sizes []int) (held, size, months, reach *chart) {
	first, years := chartYears(data)
	if len(years) == 0 {
		return nil, nil, nil, nil
	}
	byYear := make([][]int, len(years))
	var byMonth [12]int
	last := data.ExportDate.UTC().Year() - 1
	for c, n := range sizes {
		date := data.CompetitionDate[c]
		year := int(date / 10000)
		if n == 0 || year < first || year-first >= len(years) {
			continue
		}
		byYear[year-first] = append(byYear[year-first], n)
		if year >= last-2 && year <= last {
			byMonth[date/100%100-1]++
		}
	}
	var counts []int
	middle, high := newSeries("Median", len(years)), newSeries("90th percentile", len(years))
	samples := 0
	for i, group := range byYear {
		counts = append(counts, len(group))
		if len(group) == 0 {
			continue
		}
		samples++
		slices.Sort(group)
		middle.values[i] = float64(group[(len(group)-1)/2]+group[len(group)/2]) / 2
		high.values[i] = float64(group[(9*len(group)-1)/10])
	}
	if samples == 0 {
		return nil, nil, nil, nil
	}
	held = yearBars(data, "How many competitions are there each year?", "Annual count of WCA competitions with published results. Each competition counts once, regardless of its events or attendance.", "blue", years, counts, "competitions")
	held.Head[1] = "Competitions"
	horizontalColumns(held)
	if samples >= 2 {
		people := scale{text: func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }, axis: func(v float64) string { return compact(int(v)) }, step: func(v float64) float64 { return max(1, axisStep(v)) }}
		size = linesChart("How big is a competition?", "Distinct competitors per competition. The median describes a typical competition; the 90th percentile is the size at or below which 90% of competitions fall."+unfinishedYear(data), "blue", years, []series{middle, high}, people, analysisWidth, wideHeight, analysisWidth-155, false)
		setWideYears(size, first)
	}
	if last-2 >= first && data.LastYear >= last && slices.Max(byMonth[:]) > 0 {
		var bars []bar
		for m, n := range byMonth {
			name, mean := time.Month(m+1).String(), float64(n)/3
			bars = append(bars, bar{Name: name, Value: mean, Text: fmt.Sprintf("%.1f", mean), Tip: []string{formatCount(n) + " competitions in three years"}, Row: []string{formatCount(n)}})
		}
		months = barChart("When do people compete?", fmt.Sprintf("Average number of competitions by calendar month, based on the three complete years from %d to %d.", last-2, last), bars, axisStep(float64(slices.Max(byMonth[:]))/3))
		months.Color, months.Head = "blue", []string{"Month", "Average competitions", "Total competitions"}
		horizontalColumns(months)
	}
	countries := make([][]bool, len(years))
	for i := range countries {
		countries[i] = make([]bool, len(data.Countries))
	}
	counts = make([]int, len(years))
	for i, c := range data.ResultCompetition {
		y := int(data.CompetitionDate[c]/10000) - first
		if y >= 0 && y < len(years) {
			country := data.ResultCountry[i]
			if !countries[y][country] {
				countries[y][country] = true
				counts[y]++
			}
		}
	}
	reach = yearBars(data, "How many countries compete each year?", "Distinct countries represented by competitors in each year's results. This measures participation, not where competitions were held.", "blue", years, counts, "countries")
	reach.Head[1] = "Countries"
	horizontalColumns(reach)
	return held, size, months, reach
}

func genderTrend(data *snapshot.Snapshot) *chart {
	first, years := chartYears(data)
	if len(years) == 0 || len(data.GenderByYear) == 0 {
		return nil
	}
	counts := data.GenderByYear[first-data.FirstYear:]
	start := slices.IndexFunc(counts, func(n snapshot.GenderYear) bool { return n.Known >= minSample })
	if start < 0 {
		return nil
	}
	counts, years, first = counts[start:], years[start:], first+start
	women := newSeries("Women", len(years))
	valid := 0
	for i, n := range counts {
		if n.Known >= minSample {
			women.values[i] = 100 * float64(n.Women) / float64(n.Known)
			valid++
		}
	}
	if valid < 2 {
		return nil
	}
	note := fmt.Sprintf("Worldwide share of women among competitors with a recorded gender, counted once per person per year. Years with fewer than %d competitors with a recorded gender are omitted.", minSample)
	c := linesChart("Who competes?", note+unfinishedYear(data), "blue", years, []series{women}, percentLines, analysisWidth, wideHeight, analysisWidth-130, false)
	c.Head = []string{"Year", "Share of women", "Women", "People with recorded gender"}
	for i, n := range counts {
		tip := []string{years[i], "Not enough data"}
		c.Rows[i] = []string{years[i], "none", "none", "none"}
		if n.Known >= minSample {
			share := percent(women.values[i], int(n.Women))
			w, known := formatCount(int(n.Women)), formatCount(int(n.Known))
			c.Rows[i] = []string{years[i], share, w, known}
			tip = []string{years[i], share + " women", w + " of " + known + " people with recorded gender"}
		}
		c.setTip(i, c.Top, 0, tip...)
	}
	setWideYears(c, first)
	return c
}

func horizontalColumns(c *chart) {
	for i := range c.Bands {
		b := &c.Bands[i]
		b.Focus = b.Path == "" && b.Icon == ""
		c.Labels = append(c.Labels, label{b.Middle, c.Bottom + 18, c.Rows[i][0]})
	}
	c.Names, c.Height = nil, int(c.Bottom)+30
}

func setWideYears(c *chart, first int) {
	c.Wide, c.XName, c.Head[0] = true, "Year", "Year"
	labelYears(c, first)
	for i := range c.Bands {
		c.Bands[i].Focus = true
		c.Bands[i].Text = stringsForRow(c.Head, c.Rows[i])
	}
}

func stringsForRow(head, row []string) string {
	text := row[0]
	for i, heading := range head[1:] {
		text += ", " + heading + ": " + row[i+1]
	}
	return text
}
