package web

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type plotPosition struct {
	X, Y, MedianX float64
	Callout       positionCallout
}

type positionCallout struct {
	X, Y, Width, TextWidth, LeadX, LeadY float64
	Label, Initials                      string
}

func profileCallout(name string, x, y, chartWidth float64) positionCallout {
	const height = 28
	const labelInset = 42
	const maxNameWidth = 192
	label, width := name, 0.0
	for i, r := range name {
		if width >= maxNameWidth-12 {
			label = strings.TrimSpace(name[:i]) + "..."
			width += 12
			break
		}
		switch {
		case unicode.IsMark(r):
		case r >= 0x2e80:
			width += 14
		case strings.ContainsRune("ilI.'- ", r):
			width += 4
		case strings.ContainsRune("MWmw", r):
			width += 11
		case unicode.IsUpper(r):
			width += 9
		default:
			width += 7
		}
	}
	var initials []rune
	for _, word := range strings.Fields(name) {
		for _, r := range word {
			if unicode.IsLetter(r) {
				initials = append(initials, unicode.ToUpper(r))
				break
			}
		}
		if len(initials) == 2 {
			break
		}
	}
	out := positionCallout{Label: label, Initials: string(initials), TextWidth: width + 4, Width: width + labelInset}
	out.X, out.Y = x+9, y-height-8
	if out.X+out.Width > chartWidth-5 {
		out.X = x - out.Width - 9
	}
	out.X = max(5, min(out.X, chartWidth-out.Width-5))
	out.LeadX, out.LeadY = max(out.X+4, min(x, out.X+out.Width-4)), out.Y+height
	if out.Y < 4 {
		out.Y = y + 8
		out.LeadY = out.Y
	}
	return out
}

func profileShare(n, total int) string {
	if n == total {
		return "100%"
	}
	share := 100 * float64(n) / float64(total)
	if share > 99.99 {
		return ">99.99%"
	}
	if n > 0 && share < .01 {
		return "<0.01%"
	}
	if share < 1 || share > 99 {
		return fmt.Sprintf("%.2f%%", share)
	}
	return fmt.Sprintf("%.1f%%", share)
}

func profilePosition(e snapshot.Event, kind snapshot.Kind, value int32, results []int32, name string, l locale.Locale) (*chart, string, string) {
	if len(results) < 30 {
		return nil, "", ""
	}
	total := len(results)
	middle := results[(total-1)/2]
	limit := func(v int32) int {
		return sort.Search(total, func(i int) bool { return results[i] > v })
	}
	markerCount := limit(value)
	share := l.PercentText(profileShare(markerCount, total))
	detail := l.Text("%s of %s competitors match or beat this result, including ties and this profile.",
		l.Count(markerCount), l.Count(total))
	c := newSizedChart("Where does this result sit?",
		l.Text("The curve shows the share who meet or beat each threshold with their all-time best %s. The dashed line marks the worldwide midpoint.", l.Text(kindName(kind))),
		"blue", 480, 226, 48, 445, 24, 181, 100, 25, 1, func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", v)) })
	c.ID, c.Name, c.XName = "world-position", "position-"+e.ID, "Result (better on the left)"
	c.Head = []string{l.Text("Result threshold"), l.Text("Share meeting threshold"), l.Text("Competitors meeting threshold"), l.Text("Valid competitors"), l.Text("Reference")}
	c.Observation = l.Text("The dot marks the best %s for %s: %s (%s match or beat it). The worldwide midpoint is %s.",
		l.Text(kindName(kind)), name, profileResult(l, e, kind, value), share, profileResult(l, e, kind, middle))
	lo, hi := results[0], results[total-1]
	adjust, reverse := func(v float64) float64 { return v }, func(v float64) float64 { return v }
	if float64(hi)/float64(lo) >= 5 {
		adjust, reverse = math.Log, math.Exp
		c.XName = "Result (log scale; better on the left)"
	}
	start, end := adjust(float64(lo)), adjust(float64(max(hi, lo+1)))
	x := func(v int32) float64 { return round(c.Left + (adjust(float64(v))-start)/(end-start)*(c.Right-c.Left)) }
	at := func(f float64) int32 { return int32(math.Round(reverse(start + f*(end-start)))) }
	var points []int32
	ticks := map[string]bool{}
	for i := 0; i <= 80; i++ {
		v := at(float64(i) / 80)
		points = append(points, v)
		if text := l.Decimal(profileAxis(e, kind, v)); i%20 == 0 && !ticks[text] {
			c.Labels = append(c.Labels, label{x(v), c.Bottom + 16, text})
			ticks[text] = true
		}
	}
	points = append(points, value, middle)
	slices.Sort(points)
	var curve strings.Builder
	for i, v := range slices.Compact(points) {
		n := limit(v)
		y := c.y(100*float64(n)/float64(total), 100)
		if i == 0 {
			fmt.Fprintf(&curve, "M%g %g", x(v), y)
		} else {
			fmt.Fprintf(&curve, "H%gV%g", x(v), y)
		}
		var ref []string
		if v == value {
			ref = append(ref, l.Text("Profile best"))
			c.Position = &plotPosition{X: x(v), Y: y, MedianX: x(middle), Callout: profileCallout(name, x(v), y, float64(c.Width))}
		}
		if v == middle {
			ref = append(ref, l.Text("Worldwide midpoint"))
		}
		c.Rows = append(c.Rows, []string{profileCSVResult(l, e, kind, v), profileShare(n, total), locale.FormatCount(n), locale.FormatCount(total), strings.Join(ref, "; ")})
	}
	c.Lines = []line{{Path: curve.String()}}
	m := c.Position
	tip := []string{m.Callout.Label, profileResult(l, e, kind, value), l.Text("%s match or beat it", share)}
	c.Bands[0] = band{X: m.X - 8, Width: 16, Middle: m.X, HitY: m.Y - 8, HitHeight: 16, Focus: true,
		Text: strings.Join([]string{name, tip[1], tip[2]}, ", ")}
	c.setTip(0, m.Y-8, 0, tip...)
	return c, share, detail
}

func profileAxis(e snapshot.Event, kind snapshot.Kind, v int32) string {
	if e.Format == "time" {
		if v >= 6000 {
			return clock(float64(v) / 100)
		}
		return fmt.Sprintf("%g s", math.Round(float64(v)/10)/10)
	}
	if kind == snapshot.Average {
		return fmt.Sprintf("%g", float64(v)/100)
	}
	return fmt.Sprint(v)
}
