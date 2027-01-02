package analysis

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func competitionTrends(data *snapshot.Snapshot, sizes []int) (held, size, months, reach *chart.Chart) {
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
	middle, high := chart.NewSeries("Median", len(years)), chart.NewSeries("90th percentile", len(years))
	samples := 0
	for i, group := range byYear {
		counts = append(counts, len(group))
		if len(group) == 0 {
			continue
		}
		samples++
		slices.Sort(group)
		middle.Values[i] = float64(group[(len(group)-1)/2]+group[len(group)/2]) / 2
		high.Values[i] = float64(group[(9*len(group)-1)/10])
	}
	if samples == 0 {
		return nil, nil, nil, nil
	}
	held = trendYearBars(data, "How many competitions are there each year?", "Annual count of WCA competitions with published results. Each competition counts once, regardless of its events or attendance.", years, counts, "Competitions", "competitions")
	if samples >= 2 {
		size = chart.Localized(func(l locale.Locale) *chart.Chart {
			format := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
			people := chart.Scale{Text: func(v float64) string { return l.Decimal(format(v)) },
				Axis: func(v float64) string { return l.CompactCount(int(v)) }, Step: func(v float64) float64 { return max(1, chart.AxisStep(v)) }}
			c := chart.SizedLines("How big is a competition?",
				l.Text("Distinct competitors per competition. The median describes a typical competition; the 90th percentile is the size at or below which 90% of competitions fall.")+localUnfinishedYear(l, data),
				"blue", years, []chart.Series{{Name: l.Text(middle.Name), Values: middle.Values}, {Name: l.Text(high.Name), Values: high.Values}}, people, chart.WideWidth, chart.WideHeight, false)
			c.LocalizeWideYears(first, l)
			for i, values := range [2][]float64{middle.Values, high.Values} {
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
		months = chart.Localized(func(l locale.Locale) *chart.Chart {
			var bars []chart.Bar
			for m, n := range byMonth {
				name, mean := l.Text(time.Month(m+1).String()), float64(n)/3
				bars = append(bars, chart.Bar{Name: name, Value: mean, Text: l.Decimal(fmt.Sprintf("%.1f", mean)),
					Tip: []string{l.Text("%s competitions in three years", l.Count(n))}, Row: []string{locale.FormatCount(n)}})
			}
			c := chart.Bars("When do people compete?",
				l.Text("Average number of competitions by calendar month, based on the three complete years from %d to %d.", last-2, last),
				bars, chart.AxisStep(float64(slices.Max(byMonth[:]))/3))
			c.Color, c.Head = "blue", l.Labels("Month", "Average competitions", "Total competitions")
			chart.HorizontalColumns(c)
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

func trendYearBars(data *snapshot.Snapshot, title, note string, years []string, counts []int, heading, unit string) *chart.Chart {
	return annualCountChart(data, title, note, "blue", years, counts, heading, unit, true)
}

func annualCountChart(data *snapshot.Snapshot, title, note, color string, years []string, counts []int, heading, unit string, horizontal bool) *chart.Chart {
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		bars := make([]chart.Bar, len(counts))
		for i, n := range counts {
			bars[i] = chart.Bar{Name: years[i], Value: float64(n), Text: l.Count(n), Tip: []string{l.Text(unit)}}
		}
		unfinished := localUnfinishedYear(l, data)
		bars[len(bars)-1].Faint = unfinished != ""
		c := countChart(title, l.Text(note)+unfinished, color, bars)
		c.Head = l.Labels("Year", heading)
		if horizontal {
			chart.HorizontalColumns(c)
		}
		for i, n := range counts {
			c.Rows[i][1] = locale.FormatCount(n)
		}
		return c
	})
}

func genderTrend(data *snapshot.Snapshot) *chart.Chart {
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
	women := chart.NewSeries("Women", len(years))
	valid := 0
	for i, n := range counts {
		if n.Known >= minSample {
			women.Values[i] = 100 * float64(n.Women) / float64(n.Known)
			valid++
		}
	}
	if valid < 2 {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		note := l.Text("Worldwide share of women among competitors with a recorded gender, counted once per person per year. Years with fewer than %d competitors with a recorded gender are omitted.", minSample)
		pct := chart.PercentScale
		pct.Text = func(v float64) string { return l.PercentText(chart.PercentScale.Text(v)) }
		pct.Axis = func(v float64) string { return l.PercentText(chart.PercentScale.Axis(v)) }
		c := chart.SizedLines("What share of competitors are women?", note+localUnfinishedYear(l, data), "blue", years, []chart.Series{{Name: l.Text(women.Name), Values: women.Values}}, pct, chart.WideWidth, chart.WideHeight, false)
		c.Head = l.Labels("Year", "Share of women", "Women", "People with recorded gender")
		for i, n := range counts {
			tip := []string{years[i], l.Text("Not enough data")}
			c.Rows[i] = []string{years[i], "none", "none", "none"}
			if n.Known >= minSample {
				share := locale.Percent(women.Values[i], int(n.Women))
				w, known := int(n.Women), int(n.Known)
				c.Rows[i] = []string{years[i], share, locale.FormatCount(w), locale.FormatCount(known)}
				tip = []string{years[i], l.Text("%s women", l.PercentText(share)), l.Text("%s of %s people with recorded gender", l.Count(w), l.Count(known))}
			}
			c.SetTip(i, c.Top, 0, tip...)
		}
		c.LocalizeWideYears(first, l)
		return c
	})
}
