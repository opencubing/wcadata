package web

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/bryanlundberg/wcadata/internal/locale"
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
	held = trendYearBars(data, "How many competitions are there each year?", "Annual count of WCA competitions with published results. Each competition counts once, regardless of its events or attendance.", years, counts, "Competitions", "competitions")
	if samples >= 2 {
		size = localizedChart(func(l locale.Locale) *chart {
			format := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
			people := scale{text: func(v float64) string { return l.Decimal(format(v)) },
				axis: func(v float64) string { return l.CompactCount(int(v)) }, step: func(v float64) float64 { return max(1, axisStep(v)) }}
			c := linesChart("How big is a competition?",
				l.Text("Distinct competitors per competition. The median describes a typical competition; the 90th percentile is the size at or below which 90% of competitions fall.")+localUnfinishedYear(l, data),
				"blue", years, []series{{l.Text(middle.name), middle.values}, {l.Text(high.name), high.values}}, people, analysisWidth, wideHeight, false)
			c.localizeWideYears(first, l)
			for i, values := range [2][]float64{middle.values, high.values} {
				for j, v := range values {
					if !math.IsNaN(v) {
						c.Rows[j][i+1] = format(v)
					}
				}
			}
			return c
		})
	}
	if last-2 >= first && data.LastYear >= last && slices.Max(byMonth[:]) > 0 {
		months = localizedChart(func(l locale.Locale) *chart {
			var bars []bar
			for m, n := range byMonth {
				name, mean := l.Text(time.Month(m+1).String()), float64(n)/3
				bars = append(bars, bar{Name: name, Value: mean, Text: l.Decimal(fmt.Sprintf("%.1f", mean)),
					Tip: []string{l.Text("%s competitions in three years", l.Count(n))}, Row: []string{locale.FormatCount(n)}})
			}
			c := barChart("When do people compete?",
				l.Text("Average number of competitions by calendar month, based on the three complete years from %d to %d.", last-2, last),
				bars, axisStep(float64(slices.Max(byMonth[:]))/3))
			c.Color, c.Head = "blue", l.Labels("Month", "Average competitions", "Total competitions")
			horizontalColumns(c)
			for i, b := range bars {
				c.Rows[i][1] = fmt.Sprintf("%.1f", b.Value)
				if l.Tag != "en" {
					c.Labels[i].Text = l.ShortMonth(time.Month(i + 1).String())
				}
			}
			return c
		})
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
	reach = trendYearBars(data, "How many countries compete each year?", "Distinct countries represented by competitors in each year's results. This measures participation, not where competitions were held.", years, counts, "Countries", "countries")
	return held, size, months, reach
}

func trendYearBars(data *snapshot.Snapshot, title, note string, years []string, counts []int, heading, unit string) *chart {
	return annualCountChart(data, title, note, "blue", years, counts, heading, unit, true)
}

func annualCountChart(data *snapshot.Snapshot, title, note, color string, years []string, counts []int, heading, unit string, horizontal bool) *chart {
	return localizedChart(func(l locale.Locale) *chart {
		bars := make([]bar, len(counts))
		for i, n := range counts {
			bars[i] = bar{Name: years[i], Value: float64(n), Text: l.Count(n), Tip: []string{l.Text(unit)}}
		}
		unfinished := localUnfinishedYear(l, data)
		bars[len(bars)-1].Faint = unfinished != ""
		c := countChart(title, l.Text(note)+unfinished, color, bars)
		c.Head = l.Labels("Year", heading)
		if horizontal {
			horizontalColumns(c)
		}
		for i, n := range counts {
			c.Rows[i][1] = locale.FormatCount(n)
		}
		return c
	})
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
	return localizedChart(func(l locale.Locale) *chart {
		note := l.Text("Worldwide share of women among competitors with a recorded gender, counted once per person per year. Years with fewer than %d competitors with a recorded gender are omitted.", minSample)
		pct := percentLines
		pct.text = func(v float64) string { return l.PercentText(percentLines.text(v)) }
		pct.axis = func(v float64) string { return l.PercentText(percentLines.axis(v)) }
		c := linesChart("What share of competitors are women?", note+localUnfinishedYear(l, data), "blue", years, []series{{l.Text(women.name), women.values}}, pct, analysisWidth, wideHeight, false)
		c.Head = l.Labels("Year", "Share of women", "Women", "People with recorded gender")
		for i, n := range counts {
			tip := []string{years[i], l.Text("Not enough data")}
			c.Rows[i] = []string{years[i], "none", "none", "none"}
			if n.Known >= minSample {
				share := locale.Percent(women.values[i], int(n.Women))
				w, known := int(n.Women), int(n.Known)
				c.Rows[i] = []string{years[i], share, locale.FormatCount(w), locale.FormatCount(known)}
				tip = []string{years[i], l.Text("%s women", l.PercentText(share)), l.Text("%s of %s people with recorded gender", l.Count(w), l.Count(known))}
			}
			c.setTip(i, c.Top, 0, tip...)
		}
		c.localizeWideYears(first, l)
		return c
	})
}

func horizontalColumns(c *chart) {
	icons := 0.0
	for _, b := range c.Bands {
		if b.Icon != "" {
			icons = barIcon + 8
		}
	}
	for i := range c.Bands {
		b := &c.Bands[i]
		b.Focus = b.Path == "" && b.Icon == ""
		c.Labels = append(c.Labels, label{b.Middle, c.Bottom + 18 + icons, c.Rows[i][0]})
	}
	c.Names, c.Height = nil, int(c.Bottom+30+icons)
}

func setWideYears(c *chart, first int) {
	c.Wide, c.XName, c.Head[0] = true, "Year", "Year"
	labelYears(c, first)
	for i := range c.Bands {
		c.Bands[i].Focus = true
		c.Bands[i].Text = stringsForRow(c.Head, c.Rows[i])
	}
}

func (c *chart) localizeWideYears(first int, l locale.Locale) {
	setWideYears(c, first)
	c.Head[0] = l.Text("Year")
	if l.Tag != "en" {
		for i := range c.Bands {
			c.Bands[i].Text = ""
		}
	}
}

func stringsForRow(head, row []string) string {
	text := row[0]
	for i, heading := range head[1:] {
		text += ", " + heading + ": " + row[i+1]
	}
	return text
}
