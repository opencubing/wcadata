package analysis

import (
	"fmt"
	"math"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func profileProgress(e snapshot.Event, kind snapshot.Kind, best int32, visits []profileVisit, l locale.Locale) *chart.Chart {
	if len(visits) < 2 || visits[0].date == visits[len(visits)-1].date {
		return nil
	}
	first, last := int(visits[0].date/10000), int(visits[len(visits)-1].date/10000)
	years := yearNames(first, last-first+1)
	var marks []profileVisit
	var record int32
	for _, v := range visits {
		if record != 0 && v.result >= record {
			continue
		}
		record = v.result
		if len(marks) > 0 && marks[len(marks)-1].date == v.date {
			marks[len(marks)-1] = v
		} else {
			marks = append(marks, v)
		}
	}
	firstVisit := marks[0]
	s := scaleOf(e, kind, float64(firstVisit.result))
	value := func(v int32) float64 { return s.Value(float64(v)) }
	if e.Format == "multi" {
		value = func(v int32) float64 {
			solved, missed, _ := multiResult(v)
			return float64(solved - missed)
		}
	}
	unit := "seconds"
	switch e.Format {
	case "number":
		unit = "moves"
	case "multi":
		unit = "points"
	}
	note := l.Text("The best %s to date, in %s. A step marks a new personal best on the competition start date. The line ends at the most recent competition with a valid result.", l.Text(KindName(kind)), l.Text(unit))
	if e.Format == "multi" {
		note += " " + l.Text("Points are shown without time tiebreaks.")
	}
	highest, lowest := 0.0, 0.0
	for _, m := range marks {
		highest, lowest = max(highest, value(m.result)), min(lowest, value(m.result))
	}
	step := s.Step(highest - lowest)
	base := math.Floor(lowest/step) * step
	top := chart.AxisTop(highest-base, step)
	c := chart.New("How the personal best moved", note, "blue", 480, 215, 42, 450, 19, 181, top, step, len(years),
		func(v float64) string { return l.Decimal(s.Axis(v + base)) })
	c.ID, c.Name, c.XName = "progress", "progress-"+e.ID, "Competition year"
	c.Head = []string{l.Text("Competition start"), l.Text("Standing personal best")}
	bestVisit := marks[len(marks)-1]
	if len(marks) > 1 {
		c.Observation = l.Text("The best on the first competition date was %s (%s); it reached %s on %s.",
			profileResult(l, e, kind, firstVisit.result), localProfileDate(l, firstVisit.date, "Jan 2, 2006"), profileResult(l, e, kind, best), localProfileDate(l, bestVisit.date, "Jan 2, 2006"))
	} else {
		c.Observation = l.Text("The best %s still comes from the first competition date with a valid result: %s on %s.",
			l.Text(KindName(kind)), profileResult(l, e, kind, best), localProfileDate(l, bestVisit.date, "Jan 2, 2006"))
	}
	var path strings.Builder
	y := func(v int32) float64 { return c.Y(value(v)-base, top) }
	x := func(date uint32) float64 { return recordX(c, first, len(years), date) }
	for i, v := range marks {
		if i == 0 {
			fmt.Fprintf(&path, "M%g %g", x(v.date), y(v.result))
		} else {
			fmt.Fprintf(&path, "H%gV%g", x(v.date), y(v.result))
		}
		c.Rows = append(c.Rows, []string{v.dateText("2006-01-02"), profileCSVResult(l, e, kind, v.result)})
	}
	lastVisit := visits[len(visits)-1]
	if lastVisit.date != bestVisit.date {
		c.Rows = append(c.Rows, []string{lastVisit.dateText("2006-01-02"), profileCSVResult(l, e, kind, best)})
	}
	fmt.Fprintf(&path, "H%g", x(lastVisit.date))
	c.Lines = []chart.Line{{Path: path.String(), X: x(lastVisit.date), Y: y(best)}}
	j := 0
	for i := range c.Bands {
		year := first + i
		if year == first || year == last || year%5 == 0 && year-first >= 2 && last-year >= 2 {
			c.Labels = append(c.Labels, chart.Label{X: c.Bands[i].Middle, Y: c.Bottom + 15, Text: years[i]})
		}
		date := uint32(year*10000 + 1231)
		if i == len(years)-1 {
			date = lastVisit.date
		}
		for j+1 < len(marks) && marks[j+1].date <= date {
			j++
		}
		pb := marks[j]
		b := &c.Bands[i]
		b.MarkerX, b.Points = x(date), []chart.Point{{Y: y(pb.result)}}
		tip := []string{l.Text("Standing best in %s", years[i]), profileResult(l, e, kind, pb.result), l.Text("Set %s", localProfileDate(l, pb.date, "Jan 2, 2006"))}
		b.Focus, b.Text = true, strings.Join(tip, ", ")
		c.SetTip(i, y(pb.result)-10, 4, tip...)
	}
	return c
}

func profileRecent(data *snapshot.Snapshot, e snapshot.Event, kind snapshot.Kind, best int32, visits []profileVisit, l locale.Locale) *chart.Chart {
	if len(visits) < 2 || e.Format == "multi" {
		return nil
	}
	visits = visits[max(0, len(visits)-6):]
	gap := func(v int32) float64 { return 100 * float64(v-best) / float64(best) }
	n := len(visits)
	highest := 0.0
	for _, v := range visits {
		highest = max(highest, gap(v.result))
	}
	quantity := "over the personal best"
	if e.Format == "time" {
		quantity = "slower than the personal best"
	}
	note := l.Text("The best valid %s at each of the last %d competitions, compared with the all-time personal best of %s. Zero matches the best.", l.Text(KindName(kind)), n, profileResult(l, e, kind, best))
	c := chart.New("How close are the latest results?", note,
		"green", 480, 67+25*n, 99, 449, 18, float64(18+25*n), 0, 0, n, nil)
	c.ID, c.Name, c.XName, c.PlainTips = "recent-form", "recent-"+e.ID, "Percent "+quantity, true
	c.Head = []string{l.Text("Competition"), l.Text("Competition start"), l.Text("Best at competition"), l.Text("Personal best"), l.Text(c.XName)}
	step := max(1, chart.AxisStep(highest))
	top := max(step*3, chart.AxisTop(highest, step))
	x := func(v float64) float64 { return chart.Round(c.Left + v/top*(c.Right-c.Left)) }
	for v := 0.0; v <= top; v += step {
		c.Labels = append(c.Labels, chart.Label{X: x(v), Y: c.Bottom + 17, Text: l.PercentText(fmt.Sprintf("%g%%", v))})
	}
	for i := range n {
		visit := visits[n-1-i]
		diff := gap(visit.result)
		y, at := float64(30+25*i), x(diff)
		competition := data.CompetitionName.At(int(visit.competition))
		result, deviation := profileCSVResult(l, e, kind, visit.result), fmt.Sprintf("%.1f%%", diff)
		c.Intervals = append(c.Intervals, chart.Interval{Name: localProfileDate(l, visit.date, "Jan 2 '06"), Low: c.Left, Mid: at, High: at, Y: y, LabelX: c.AxisX()})
		c.Rows = append(c.Rows, []string{competition, visit.dateText("2006-01-02"), result, profileCSVResult(l, e, kind, best), deviation})
		tip := []string{competition, localProfileDate(l, visit.date, "Jan 2, 2006"), profileResult(l, e, kind, visit.result), l.PercentText(deviation) + " " + l.Text(quantity)}
		c.Bands[i] = chart.Band{X: c.Left - 7, Width: at - c.Left + 14, Middle: at, HitY: y - 8, HitHeight: 16, Focus: true, Text: strings.Join(tip, ", ")}
		c.SetTip(i, y-10, 4, tip...)
	}
	latest := visits[n-1]
	if latest.result == best {
		c.Observation = l.Text("The latest valid result matched the personal best at %s on %s.", data.CompetitionName.At(int(latest.competition)), localProfileDate(l, latest.date, "Jan 2, 2006"))
	} else {
		c.Observation = l.Text("The latest valid result was %s: %s %s.", profileResult(l, e, kind, latest.result), l.PercentText(fmt.Sprintf("%.1f%%", gap(latest.result))), l.Text(quantity))
	}
	return c
}
