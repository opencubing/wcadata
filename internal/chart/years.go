package chart

import (
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

func LabelYears(c *Chart, first int) {
	every := 5
	if len(c.Bands) <= 6 {
		every = 1
	}
	for i, b := range c.Bands {
		if y := first + i; y%every == 0 {
			c.Labels = append(c.Labels, Label{b.Middle, c.Bottom + 16, strconv.Itoa(y)})
		}
	}
}

// YearLabels names the ends and the years that are multiples of five.
func (c *Chart) YearLabels(first int) {
	last := first + len(c.Bands) - 1
	for i, b := range c.Bands {
		if year := first + i; year == first || year == last || year%5 == 0 && year-first >= 2 && last-year >= 2 {
			c.Labels = append(c.Labels, Label{b.Middle, c.Bottom + 16, strconv.Itoa(year)})
		}
	}
}

func setWideYears(c *Chart, first int) {
	c.Wide, c.XName, c.Head[0] = true, "Year", "Year"
	LabelYears(c, first)
	for i := range c.Bands {
		c.Bands[i].Focus = true
		c.Bands[i].Text = stringsForRow(c.Head, c.Rows[i])
	}
}

func (c *Chart) LocalizeWideYears(first int, l locale.Locale) {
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
