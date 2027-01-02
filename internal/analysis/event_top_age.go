package analysis

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func topAge(data *snapshot.Snapshot, uses []eventUse) (*chart.Chart, error) {
	var events []chart.Spread
	for i, e := range data.Events {
		if uses[i].recent == 0 {
			continue
		}
		kind, err := UsualKind(data, i)
		if err != nil {
			return nil, err
		}
		ranking, err := data.Ranking(i, kind, 0)
		if err != nil {
			return nil, err
		}
		entries, total := data.Page(ranking, kind, snapshot.Region{}, 0, topPeople)
		if total < topPeople {
			continue
		}
		var dates []float64
		for _, entry := range entries {
			dates = append(dates, yearFraction(factDate(data.CompetitionDate[data.ResultCompetition[entry.Result]])))
		}
		events = append(events, chart.Summarize(ShortEvent(e), e.ID, dates))
	}
	if len(events) < 2 {
		return nil, nil
	}
	slices.SortStableFunc(events, func(a, b chart.Spread) int { return cmp.Compare(b.Mid, a.Mid) })
	low := events[0].Low
	for _, e := range events {
		low = min(low, e.Low)
	}
	low = math.Floor(low)
	high := math.Ceil(yearFraction(data.ExportDate.UTC()))
	step := max(1, math.Ceil((high-low)/12))
	high = low + math.Ceil((high-low)/step)*step
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		c := chart.Spreads(l, "How recent are the 100 best results of each event?",
			l.Text("When the 100 best people of each event set their best result: the average, or the single in events where few have an average. The dot is the median date and the line covers the middle half. The closer to today, the faster the top of that event is being renewed."),
			"orange", events, low, high, step, chart.SpreadAxis{
				Axis: func(v float64) string { return strconv.Itoa(int(math.Round(v))) },
				Raw:  func(v float64) string { return dateInYear(v).Format("2006-01-02") },
				Text: func(v float64) string { return l.Date(dateInYear(v)) },
			}, "%s people")
		c.XName = "Date of the result"
		c.Head = l.Labels("Event", "25th percentile", "Median date", "75th percentile", "People")
		newest, oldest := events[0], events[len(events)-1]
		c.Observation = l.Text("%s has the newest top 100, with a median date of %s. The oldest is %s, with %s.",
			l.Text(newest.Name), l.Date(dateInYear(newest.Mid)), l.Text(oldest.Name), l.Date(dateInYear(oldest.Mid)))
		return c
	}), nil
}

func yearFraction(t time.Time) float64 {
	start := time.Date(t.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	return float64(t.Year()) + float64(t.Sub(start))/float64(start.AddDate(1, 0, 0).Sub(start))
}

func dateInYear(v float64) time.Time {
	start := time.Date(int(v), 1, 1, 0, 0, 0, 0, time.UTC)
	return start.Add(time.Duration((v - math.Floor(v)) * float64(start.AddDate(1, 0, 0).Sub(start)))).Round(24 * time.Hour)
}
