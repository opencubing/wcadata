package analysis

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// The slowest result is in the units of the export.
func scaleOf(e snapshot.Event, kind snapshot.Kind, slowest float64) chart.Scale {
	whole := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	hundredth := func(v float64) float64 { return v / 100 }
	wholeStep := func(highest float64) float64 { return max(1, chart.AxisStep(highest)) }
	switch {
	case e.Format == "multi":
		// The first two digits are 99 minus the points.
		return chart.Scale{Name: "points", Minutes: false, Value: func(v float64) float64 { return 99 - math.Floor(v/1e7) }, Text: whole, Axis: whole, Step: wholeStep}
	case e.Format == "number" && kind == snapshot.Single:
		return chart.Scale{Name: "moves", Minutes: false, Value: func(v float64) float64 { return v }, Text: whole, Axis: whole, Step: wholeStep}
	case e.Format == "number":
		return chart.Scale{Name: "moves", Minutes: false, Value: hundredth, Text: func(v float64) string { return fmt.Sprintf("%.2f", v) }, Axis: whole, Step: wholeStep}
	case slowest < 60_00:
		return chart.Scale{Name: "seconds", Minutes: false, Value: hundredth, Text: chart.TimeText, Axis: whole, Step: wholeStep}
	}
	return chart.Scale{Name: "minutes and seconds", Minutes: true, Value: hundredth, Text: chart.TimeText, Axis: chart.Clock, Step: chart.ClockStep}
}

// Few people have an average in the long events, and none in multi-blind.
func UsualKind(data *snapshot.Snapshot, event int) (snapshot.Kind, error) {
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

func ShortEvent(e snapshot.Event) string { return strings.TrimSuffix(e.Name, " Cube") }
