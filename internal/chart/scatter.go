package chart

import (
	"math"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

type ScatterPoint struct {
	Name, Text string
	X, Y       float64
	Tip, Row   []string
	Class      string
	Icon       string
}

type ScatterTarget struct {
	MinPeople, MaxSeconds float64
	Label                 string
}

func LogScatter(title, note, color, xName string, yAxis func(float64) string, points []ScatterPoint, target *ScatterTarget) *Chart {
	return LocalLogScatter((locale.Locale{Tag: "en"}), title, note, color, xName, yAxis, points, target)
}

func LocalLogScatter(l locale.Locale, title, note, color, xName string, yAxis func(float64) string, points []ScatterPoint, target *ScatterTarget) *Chart {
	const (
		height = 276
		left   = 64
		right  = WideWidth - 32
		top    = 24
		bottom = height - 48
	)
	minX, maxX, highest := points[0].X, points[0].X, 0.0
	for _, p := range points {
		minX, maxX = min(minX, p.X), max(maxX, p.X)
		highest = max(highest, p.Y)
	}
	if target != nil {
		minX, maxX = min(minX, target.MinPeople/2), max(maxX, target.MinPeople*2)
		highest = max(highest, target.MaxSeconds*2)
	}
	step := AxisStep(highest)
	c := New(title, note, color, WideWidth, height, left, right, top, bottom, highest, step, 1, yAxis)
	c.Bands = c.Bands[:0]
	c.Wide, c.TipMain = true, 2
	c.XName = xName
	lo, hi := math.Floor(math.Log10(minX)), math.Ceil(math.Log10(maxX))
	if hi == lo {
		hi = lo + 1
	}
	x := func(v float64) float64 {
		return Round(left + (math.Log10(v)-lo)/(hi-lo)*(right-left))
	}
	y := func(v float64) float64 {
		pos := c.Y(v, AxisTop(highest, step))
		if target != nil {
			return Round(c.Top + c.Bottom - pos)
		}
		return pos
	}
	if target != nil {
		c.Quadrant = &quadrant{X: x(target.MinPeople), Y: y(target.MaxSeconds), Label: target.Label}
		for i := range c.Grid {
			grid := &c.Grid[i]
			grid.Y = Round(c.Top + c.Bottom - grid.Y)
			grid.TextY, grid.Zero = grid.Y+4, false
		}
	}
	for p := lo; p <= hi; p++ {
		v := math.Pow(10, p)
		c.Labels = append(c.Labels, Label{x(v), bottom + 16, l.CompactCount(int(v))})
	}
	for i, p := range points {
		x, y := x(p.X), y(p.Y)
		c.Dots = append(c.Dots, dot{X: x, Y: y, R: 6, Class: p.Class})
		// The hit area is the visible size of the dot, so that neighbors do not steal its hover.
		c.Bands = append(c.Bands, Band{X: x - 8, Width: 16, Middle: x, HitY: y - 8, HitHeight: 16, LinkIcon: p.Icon, Text: strings.Join(append([]string{p.Name, p.Text}, p.Tip...), ", "), Color: p.Class})
		c.SetTip(i, y-10, 8, append([]string{p.Name, p.Text}, p.Tip...)...)
		c.Rows = append(c.Rows, append([]string{p.Name}, p.Row...))
	}
	return c
}
