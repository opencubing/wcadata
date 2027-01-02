package analysis

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func competitorStack(data *snapshot.Snapshot) *chart.Chart {
	first, years := chartYears(data)
	if len(years) == 0 {
		return nil
	}
	totals := make([]int, len(years))
	for _, competed := range peopleByYear(data, 0, len(data.ResultPerson), first) {
		addYears(totals, competed)
	}
	if slices.Max(totals) == 0 {
		return nil
	}
	newPeople := make([]int, len(years))
	for _, starts := range startsByCountry(data, first, len(years)) {
		for i, n := range starts {
			newPeople[i] += n
		}
	}
	groups := make([][]int, len(years))
	for i, n := range totals {
		groups[i] = []int{newPeople[i], n - newPeople[i]}
	}
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		return stackYears(data, "How many people compete each year?",
			l.Text("Distinct competitors per year, split between those making their WCA debut and those who had competed before."),
			"blue", first, years, groups, []chart.Legend{{Color: "first-time", Name: "First time"}, {Color: "returning", Name: "Returning"}}, false, "Total people", l)
	})
}

func topHistory(data *snapshot.Snapshot, event int) (*chart.Chart, error) {
	first, years := chartYears(data)
	kind, err := UsualKind(data, event)
	if err != nil {
		return nil, err
	}
	groups := make([][]int, len(years))
	start, samples := -1, 0
	seen := make([]bool, len(data.Continents))
	for i := range years {
		r, err := data.Ranking(event, kind, first+i)
		if err != nil {
			return nil, err
		}
		entries, total := data.Page(r, kind, snapshot.Region{}, 0, topPeople)
		if total < topPeople {
			continue
		}
		if start < 0 {
			start = i
		}
		samples++
		groups[i] = make([]int, len(data.Continents))
		for _, e := range entries {
			c := data.Countries[data.ResultCountry[e.Result]].Continent
			groups[i][c]++
			seen[c] = true
		}
	}
	if samples < 2 {
		return nil, nil
	}
	var legendItems []chart.Legend
	for i, c := range data.Continents {
		if seen[i] {
			legendItems = append(legendItems, chart.Legend{Color: slug(c.Name), Name: c.Name})
		}
	}
	for i, group := range groups {
		if group == nil {
			continue
		}
		var kept []int
		for j, n := range group {
			if seen[j] {
				kept = append(kept, n)
			}
		}
		groups[i] = kept
	}
	e := data.Events[event]
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		note := l.Text("Continental representation among the 100 fastest %s %ss each year. A competitor is assigned to the country they represented when they set the result.",
			l.Text(ShortEvent(e)), l.Text(KindName(kind)))
		return stackYears(data, "How did the world top 100 change?", note, "mixed", first+start, years[start:], groups[start:], legendItems, true, "Total people", l)
	}), nil
}

func stackYears(data *snapshot.Snapshot, title, note, color string, first int, years []string, groups [][]int, parts []chart.Legend, share bool, total string, l locale.Locale) *chart.Chart {
	totals := make([]int, len(years))
	for i, group := range groups {
		for _, n := range group {
			totals[i] += n
		}
	}
	highest, width := float64(slices.Max(totals)), max(chart.WideWidth, 64+54*len(years))
	step := max(1, chart.AxisStep(highest))
	axis := func(v float64) string { return l.CompactCount(int(v)) }
	if share {
		highest, width, step = 100, max(chart.WideWidth, 64+28*len(years)), 25
		axis = func(v float64) string { return l.PercentText(strconv.Itoa(int(v)) + "%") }
	}
	top := chart.AxisTop(highest, step)
	unfinished := localUnfinishedYear(l, data)
	c := chart.New(title, note+unfinished, color, width, chart.WideHeight, 58, float64(width-8), 24, chart.WideHeight-34, top, step, len(years), axis)
	c.PlainTips = true
	c.Legend, c.Head = parts, l.Labels("Year")
	for _, part := range parts {
		c.Head = append(c.Head, l.Text(part.Name))
	}
	c.Head = append(c.Head, l.Text(total))
	for i, year := range years {
		count, sum := totals[i], 0.0
		b := c.Bands[i]
		tip, row := []string{year}, []string{year}
		tipGroups := []string{""}
		for j, part := range parts {
			raw, text := "none", l.Text("none")
			if group := groups[i]; group != nil {
				n := group[j]
				size := float64(n)
				raw, text = locale.FormatCount(n), l.Count(n)
				if share {
					size = 100 * size / float64(count)
					raw, text = locale.Percent(size, n), l.Percentage(size, n)
				}
				if n > 0 {
					left, right := chart.Round(b.Middle-b.Width*.34), chart.Round(b.Middle+b.Width*.34)
					y, base := c.Y(sum+size, top), c.Y(sum, top)
					path := fmt.Sprintf("M%g %gH%gV%gH%gZ", left, y, right, base, left)
					c.Columns = append(c.Columns, chart.Column{Path: path, Color: part.Color, Faint: i == len(years)-1 && unfinished != ""})
				}
				sum += size
			}
			tip, row = append(tip, l.Text(part.Name)+": "+text), append(row, raw)
			tipGroups = append(tipGroups, part.Color)
		}
		raw, text := locale.FormatCount(count), l.Count(count)
		if groups[i] == nil {
			raw, text = "none", l.Text("none")
		}
		if !share {
			c.Values = append(c.Values, chart.BarValue{Label: chart.Label{X: b.Middle, Y: c.Y(sum, top) - 6, Text: text}})
		}
		c.Bands[i].TipGroups = append(tipGroups, "")
		c.SetTip(i, c.Top, 0, append(tip, l.Text(total)+": "+text)...)
		c.Rows = append(c.Rows, append(row, raw))
	}
	c.LocalizeWideYears(first, l)
	return c
}
