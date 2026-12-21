package web

import (
	"fmt"
	"strconv"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func returnTiming(days []int, total, firstYear, lastYear int) *chart {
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
	text := func(v float64) string { return fmt.Sprintf("%.1f%%", v) }
	c := lineChart("How soon do newcomers compete again?",
		fmt.Sprintf("Cumulative share of %d to %d newcomers who entered another competition on a later start date, with at least 90 days of follow-up. Checkpoints are 15 days apart; the first later date counts, regardless of event or result.", firstYear, lastYear),
		"blue", names, []series{{name: "", values: shares}},
		scale{text: text, axis: func(v float64) string { return fmt.Sprintf("%g%%", v) }, step: axisStep})
	c.Head = []string{"Days since debut", "Cumulative share", "Returned by this day", "Eligible newcomers"}
	c.XName = "Days since debut"
	for i := range c.Rows {
		c.Rows[i] = append(c.Rows[i], formatCount(counts[i]), formatCount(total))
		c.Bands[i].Focus = true
		c.Bands[i].Text = fmt.Sprintf("Day %s: %s, %s of %s newcomers", names[i], text(shares[i]), formatCount(counts[i]), formatCount(total))
		c.setTip(i, c.Top, 0, "Day "+names[i], text(shares[i])+" returned", formatCount(counts[i])+" of "+formatCount(total))
		if i%2 == 0 {
			c.Labels = append(c.Labels, label{c.Bands[i].Middle, c.Bottom + 16, names[i]})
		}
	}
	c.Observation = fmt.Sprintf("By day 30, %s of %s newcomers had returned (%s). By day 90, that rose to %s (%s).",
		formatCount(counts[2]), formatCount(total), text(shares[2]), formatCount(running), text(shares[len(shares)-1]))
	return c
}

func calendarSeasonality(data *snapshot.Snapshot, sizes []int) *chart {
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
	c := &chart{Title: "When is competition season around the world?", Color: "blue", Wide: true,
		Note: fmt.Sprintf("Each cell is a month's share of its continent's competitions with results, pooled across %d to %d by start date. Darker cells mean a larger share on the same scale. Only single-country hosts and continents with at least 100 competitions are included.", first, last),
		Head: []string{"Host continent"}}
	for i := range 12 {
		name := time.Month(i + 1).String()
		c.Head = append(c.Head, name)
		c.HeatHeaders = append(c.HeatHeaders, heatHeading{Name: name[:3]})
	}
	c.Head = append(c.Head, "Competitions")
	highest := 0.0
	for i, counts := range months {
		total := 0
		for _, n := range counts {
			total += n
		}
		if total < minSample {
			continue
		}
		name := data.Continents[i].Name
		row := []string{name}
		var cells []heatCell
		for m, n := range counts {
			share := 100 * float64(n) / float64(total)
			text := percent(share, n)
			detail := fmt.Sprintf("%s of %s competitions", formatCount(n), formatCount(total))
			tone := max(0, min(4, int(share/2)-2))
			row = append(row, fmt.Sprintf("%s (%s)", text, formatCount(n)))
			cells = append(cells, heatCell{text, detail, tone})
			if share > highest {
				highest = share
				c.Observation = fmt.Sprintf("The strongest monthly peak was %s in %s: %s of the continent's calendar (%s). If competitions were spread evenly, each month would account for about 8.3%%.", time.Month(m+1), name, text, detail)
			}
		}
		c.Heat = append(c.Heat, cells)
		c.Rows = append(c.Rows, append(row, formatCount(total)))
	}
	if len(c.Heat) < 2 {
		return nil
	}
	return c
}
