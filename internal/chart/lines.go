package chart

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

// A NaN means that there is no data, and the line stops there.
type Series struct {
	Name   string
	Values []float64
}

func (c *Chart) SetSeriesRows(all []Series, format func(float64) string) {
	for i, metric := range all {
		for j, value := range metric.Values {
			if !math.IsNaN(value) {
				c.Rows[j][i+1] = format(value)
			}
		}
	}
}

func NewSeries(name string, bands int) Series {
	s := Series{name, make([]float64, bands)}
	for i := range s.Values {
		s.Values[i] = math.NaN()
	}
	return s
}

func Lines(title, note, color string, names []string, all []Series, scale Scale) *Chart {
	return SizedLines(title, note, color, names, all, scale, CardWidth, CardHeight, false)
}

func Steps(title, note, color string, names []string, all []Series, scale Scale, width int) *Chart {
	return SizedLines(title, note, color, names, all, scale, width, WideHeight, true)
}

func SizedLines(title, note, color string, names []string, all []Series, scale Scale, width, height int, stepped bool) *Chart {
	highest := 0.0
	for _, s := range all {
		for _, v := range s.Values {
			if !math.IsNaN(v) {
				highest = max(highest, v)
			}
		}
	}
	format, step := scale.Text, scale.Step(highest)
	top := AxisTop(highest, step)
	labels, space := endLabels(all, format, float64(width)*.32)
	right := float64(width) - space
	c := New(title, note, color, width, height, plotLeft, right, plotTop, float64(height-34), top, step, len(names), scale.Axis)
	c.Head = []string{""}
	if len(all) == 1 {
		c.TipMain = 2
	}
	for i, s := range all {
		var path strings.Builder
		l := Line{Name: s.Name, Label: labels[i]}
		command := "M"
		for j, v := range s.Values {
			if math.IsNaN(v) {
				command = "M"
				continue
			}
			l.X, l.Y, l.Value = c.Bands[j].Middle, c.Y(v, top), format(v)
			if stepped && command == "L" {
				fmt.Fprintf(&path, "H%gV%g", l.X, l.Y)
			} else {
				fmt.Fprintf(&path, "%s%g %g", command, l.X, l.Y)
			}
			command = "L"
			c.Bands[j].Points = append(c.Bands[j].Points, Point{Line: i, Y: l.Y})
		}
		l.Path, l.LabelX, l.LabelY = path.String(), l.X+LineLabelGap, l.Y
		c.Lines = append(c.Lines, l)
		c.Head = append(c.Head, s.Name)
	}
	c.SpreadLabels()
	for j, name := range names {
		tip, row := []string{name}, []string{name}
		groups := []string{""}
		for i, s := range all {
			text := "none"
			if !math.IsNaN(s.Values[j]) {
				text = format(s.Values[j])
				if len(all) == 1 {
					tip = append(tip, text, s.Name)
				} else {
					tip = append(tip, text+"  "+s.Name)
				}
				groups = append(groups, "series-"+strconv.Itoa(i))
			}
			row = append(row, text)
		}
		if len(all) > 1 {
			c.Bands[j].TipGroups = groups
		}
		c.SetTip(j, c.Top, 0, tip...)
		c.Rows = append(c.Rows, row)
	}
	return c
}

// ColorLines gives each line a color with a meaning, in place of the steps of one hue.
func (c *Chart) ColorLines(parts []Legend) {
	c.Legend = parts
	for i := range c.Lines {
		c.Lines[i].Color = parts[i].Color
	}
	for i := range c.Bands {
		b := &c.Bands[i]
		for j := range b.Points {
			color := parts[b.Points[j].Line].Color
			b.Points[j].Color, b.TipGroups[j+1] = color, color
		}
	}
}

const LineLabelGap = 11

// endLabels returns the name to put after the last value of each line, and the space they all take.
// A single line needs no name, and a name that does not fit is cut: the tooltip has it complete.
func endLabels(all []Series, format func(float64) string, limit float64) ([]string, float64) {
	labels, widest := make([]string, len(all)), 0.0
	for i, s := range all {
		value := 0.0
		for _, v := range s.Values {
			if !math.IsNaN(v) {
				value = textWidth(format(v)) * 1.2
			}
		}
		if len(all) > 1 {
			name := []rune(s.Name)
			for len(name) > 0 && value+.88*textWidth(string(name)) > limit {
				name = name[:len(name)-1]
			}
			labels[i] = string(name)
			if len(name) < len([]rune(s.Name)) {
				labels[i] = strings.TrimRight(labels[i], " ,") + "…"
			}
		}
		widest = max(widest, value+.88*textWidth(labels[i]))
	}
	return labels, math.Ceil(widest) + LineLabelGap + 6
}

func (c *Chart) SpreadLabels() {
	const apart = 16
	order := make([]*Line, len(c.Lines))
	for i := range c.Lines {
		order[i] = &c.Lines[i]
	}
	// From the bottom up, so that none goes under the axis.
	slices.SortFunc(order, func(a, b *Line) int { return cmp.Compare(b.Y, a.Y) })
	for i, l := range order {
		if i > 0 {
			l.LabelY = min(l.LabelY, order[i-1].LabelY-apart)
		}
	}
}

func LocalSeries(l locale.Locale, all []Series) []Series {
	result := make([]Series, len(all))
	for i, metric := range all {
		result[i] = Series{l.Text(metric.Name), metric.Values}
	}
	return result
}
