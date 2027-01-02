package analysis

import (
	"fmt"
	"strconv"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func returnTiming(days []int, total int) *chart.Chart {
	if total < minSample {
		return nil
	}
	const checkpoint = 15
	var names []string
	var counts []int
	var shares []float64
	running := 0
	for day, n := range days {
		running += n
		if day%checkpoint == 0 {
			names = append(names, strconv.Itoa(day))
			counts = append(counts, running)
			shares = append(shares, 100*float64(running)/float64(total))
		}
	}
	if running == 0 {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		text := func(v float64) string { return l.PercentText(fmt.Sprintf("%.1f%%", v)) }
		c := chart.Lines("How soon do newcomers compete again?",
			l.Text("Cumulative share of newcomers who entered another competition on a later start date, among everyone whose debut was at least 90 days ago. Checkpoints are 15 days apart; the first later date counts, regardless of event or result."),
			"blue", names, []chart.Series{{Name: "", Values: shares}},
			chart.Scale{Text: text, Axis: func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", v)) }, Step: chart.AxisStep})
		c.Head = l.Labels("Days since debut", "Cumulative share", "Returned by this day", "Eligible newcomers")
		c.XName = "Days since debut"
		for i := range c.Rows {
			c.Rows[i][1] = fmt.Sprintf("%.1f%%", shares[i])
			c.Rows[i] = append(c.Rows[i], locale.FormatCount(counts[i]), locale.FormatCount(total))
			c.Bands[i].Focus = true
			c.Bands[i].Text = l.Text("Day %s: %s, %s of %s newcomers", names[i], text(shares[i]), l.Count(counts[i]), l.Count(total))
			c.SetTip(i, c.Top, 0, l.Text("Day %s", names[i]), l.Text("%s returned", text(shares[i])), l.Text("%s of %s", l.Count(counts[i]), l.Count(total)))
			if i%2 == 0 {
				c.Labels = append(c.Labels, chart.Label{X: c.Bands[i].Middle, Y: c.Bottom + 16, Text: names[i]})
			}
		}
		c.Observation = l.Text("By day 30, %s of %s newcomers had returned (%s). By day 90, that rose to %s (%s).",
			l.Count(counts[2]), l.Count(total), text(shares[2]), l.Count(running), text(shares[len(shares)-1]))
		return c
	})
}

func calendarSeasonality(data *snapshot.Snapshot, sizes []int) *chart.Chart {
	last := data.ExportDate.UTC().Year() - 1
	first := last - 2
	if data.FirstYear > first || data.LastYear < last {
		return nil
	}
	months := make([][12]int, len(data.Continents))
	for c, host := range data.CompetitionCountry {
		date := data.CompetitionDate[c]
		year := int(date / 10000)
		country := data.Countries[host]
		if sizes[c] > 0 && year >= first && year <= last && isSingleCountry(country) {
			months[country.Continent][date/100%100-1]++
		}
	}
	type season struct {
		name   string
		counts [12]int
		total  int
	}
	var seasons []season
	for i, counts := range months {
		total := 0
		for _, n := range counts {
			total += n
		}
		if total < minSample {
			continue
		}
		seasons = append(seasons, season{data.Continents[i].Name, counts, total})
	}
	if len(seasons) < 2 {
		return nil
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		c := &chart.Chart{Title: "When is competition season around the world?", Color: "blue", Wide: true,
			Note: l.Text("Each cell is a month's share of its continent's competitions with results, pooled across %d to %d by start date. Darker cells mean a larger share on the same scale. Only single-country hosts and continents with at least 100 competitions are included.", first, last),
			Head: l.Labels("Host continent")}
		for i := range 12 {
			name := time.Month(i + 1).String()
			c.Head = append(c.Head, l.Text(name))
			c.HeatHeaders = append(c.HeatHeaders, chart.HeatHeading{Name: l.ShortMonth(name)})
		}
		c.Head = append(c.Head, l.Text("Competitions"))
		highest := 0.0
		for _, region := range seasons {
			name := l.Text(region.name)
			row := []string{name}
			var cells []chart.HeatCell
			for m, n := range region.counts {
				share := 100 * float64(n) / float64(region.total)
				raw := locale.Percent(share, n)
				text := l.PercentText(raw)
				detail := l.Text("%s of %s competitions", l.Count(n), l.Count(region.total))
				tone := max(0, min(4, int(share/2)-2))
				row = append(row, fmt.Sprintf("%s (%s)", raw, locale.FormatCount(n)))
				cells = append(cells, chart.HeatCell{Text: text, Detail: detail, Tone: tone})
				if share > highest {
					highest = share
					c.Observation = l.Text("The strongest monthly peak was %s in %s: %s of the continent's calendar (%s). If competitions were spread evenly, each month would account for about 8.3%%.",
						l.Text(time.Month(m+1).String()), name, text, detail)
				}
			}
			c.Heat = append(c.Heat, cells)
			c.Rows = append(c.Rows, append(row, locale.FormatCount(region.total)))
		}
		return c
	})
}
