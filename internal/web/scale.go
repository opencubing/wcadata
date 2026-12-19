package web

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// scale turns the results of an event into numbers for people.
type scale struct {
	name    string
	minutes bool                  // the axis is written as m:ss
	value   func(float64) float64 // takes a result as the export stores it
	text    func(float64) string  // takes what value returns, like the others
	axis    func(float64) string
	step    func(float64) float64
}

// scaleOf returns the scale for results up to the slowest one, in the units of
// the export.
func scaleOf(e snapshot.Event, kind snapshot.Kind, slowest float64) scale {
	whole := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	hundredth := func(v float64) float64 { return v / 100 }
	wholeStep := func(highest float64) float64 { return max(1, axisStep(highest)) }
	switch {
	case e.Format == "multi":
		// The first two digits are 99 minus the points.
		return scale{"points", false, func(v float64) float64 { return 99 - math.Floor(v/1e7) }, whole, whole, wholeStep}
	case e.Format == "number" && kind == snapshot.Single:
		return scale{"moves", false, func(v float64) float64 { return v }, whole, whole, wholeStep}
	case e.Format == "number":
		return scale{"moves", false, hundredth, func(v float64) string { return fmt.Sprintf("%.2f", v) }, whole, wholeStep}
	case slowest < 60_00:
		return scale{"seconds", false, hundredth, timeText, whole, wholeStep}
	}
	return scale{"minutes and seconds", true, hundredth, timeText, clock, clockStep}
}

// suffix is the unit after a number, which a time with minutes does not need.
func (s scale) suffix() string {
	if s.minutes {
		return ""
	}
	return " " + s.name
}

// timeText writes seconds, with hundredths under a minute.
func timeText(seconds float64) string {
	if text := fmt.Sprintf("%.2f", math.Round(seconds*100)/100); seconds < 60 && text != "60.00" {
		return text
	}
	return clock(seconds)
}

// usualKind is the kind of result that compares more people. Few have an
// average in the long events, and none in multi-blind.
func usualKind(data *snapshot.Snapshot, event int) (snapshot.Kind, error) {
	var people [2]int
	for kind := range people {
		ranking, err := data.Ranking(event, snapshot.Kind(kind), 0)
		if err != nil {
			return 0, err
		}
		_, people[kind] = data.Page(ranking, snapshot.Kind(kind), snapshot.Region{}, 0, 0)
	}
	if people[snapshot.Average] > 0 && 2*people[snapshot.Average] >= people[snapshot.Single] {
		return snapshot.Average, nil
	}
	return snapshot.Single, nil
}

// shortEvent is the name of an event without the word that most of them share.
func shortEvent(e snapshot.Event) string { return strings.TrimSuffix(e.Name, " Cube") }
