package analysis

import (
	"fmt"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func landingRecords(data *snapshot.Snapshot, year int) []*chart.Chart {
	var activity, droughts, gains []chart.Bar
	for e, event := range data.Events {
		from, to := yearResultRange(data, e, year)
		var singles, averages int
		for _, flags := range data.ResultFlags[from:to] {
			if flags&snapshot.SingleRecord != 0 {
				singles++
			}
			if flags&snapshot.AverageRecord != 0 {
				averages++
			}
		}
		name := factEvent(event)
		if n := singles + averages; n > 0 {
			b := countBar(name, n, "world-record results")
			b.Icon, b.Row = event.ID, []string{locale.FormatCount(singles), locale.FormatCount(averages)}
			activity = append(activity, b)
		}
		if event.Format != "time" {
			continue
		}
		start, _ := data.EventResults(e)
		best, before, days, set, beaten := singleRecordSpan(data, start, from, to, year == 0)
		if days > 0 {
			b := countBar(name, days, "days between marks")
			b.Icon, b.Row = event.ID, []string{set.Format(time.DateOnly), beaten.Format(time.DateOnly)}
			droughts = append(droughts, b)
		}
		if before > best && best > 0 {
			gain := 100 * float64(before-best) / float64(before)
			start, end := float64(before)/100, float64(best)/100
			gains = append(gains, chart.Bar{Name: name, Icon: event.ID, Value: gain, Text: fmt.Sprintf("%.1f%%", gain),
				Tip: []string{recordTime(start), recordTime(end)}, Row: []string{fmt.Sprintf("%.2f", start), fmt.Sprintf("%.2f", end)}})
		}
	}
	frequency := localizedFacts("record-activity", "Which events saw the most world-record results?",
		"Official results marked as world records by the WCA, counting single and average separately. A tied record counts when it is marked as such in the export.", "blue",
		[]string{"Event", "Record results", "Singles", "Averages"}, leadingFacts(activity), func(l locale.Locale, b *chart.Bar) { b.Tip = l.Labels("world-record results") },
		func(l locale.Locale, bars []chart.Bar) string {
			b := bars[0]
			return l.Text("%s leads the chart with %s world-record results: %s singles and %s averages.", b.Name, b.Text, l.GroupedCount(b.Row[0]), l.GroupedCount(b.Row[1]))
		})
	drought := localizedFacts("record-drought", "Which long-standing records finally fell?",
		"The longest gap between strictly better world-best singles in each timed event, excluding marks set before the modern WCA era in 2003. A gap counts in the period when it ended.", "orange",
		[]string{"Event", "Days the old mark stood", "Set on", "Beaten on"}, leadingFacts(droughts),
		func(l locale.Locale, b *chart.Bar) { b.Tip = l.Labels("days between marks") },
		func(l locale.Locale, bars []chart.Bar) string {
			b := bars[0]
			set, beaten := b.Row[0], b.Row[1]
			if l.Tag != "en" {
				start, _ := time.Parse(time.DateOnly, set)
				end, _ := time.Parse(time.DateOnly, beaten)
				set, beaten = l.Date(start), l.Date(end)
			}
			return l.Text("The longest gap shown was %s days in %s, from %s to %s.", b.Text, b.Name, set, beaten)
		})
	note := "Percentage drop from the first recorded world-best single to the best on the export date. Includes timed events where the mark improved."
	if year != 0 {
		note = "Percentage drop from the best single before January 1 to the best by the end of the period. Includes timed events whose standing mark improved."
	}
	improvement := localizedFacts("record-improvement", "Where did the world best move most?",
		note, "blue", []string{"Event", "Reduction", "Starting seconds", "Ending seconds"}, leadingFacts(gains),
		func(l locale.Locale, b *chart.Bar) {
			b.Tip = []string{localRecordTime(l, b.Tip[0]), localRecordTime(l, b.Tip[1])}
		}, func(l locale.Locale, bars []chart.Bar) string {
			b := bars[0]
			return l.Text("%s went from %s to %s, a reduction of %s.", b.Name, b.Tip[0], b.Tip[1], b.Text)
		})
	if improvement != nil {
		improvement.More = &chart.Link{Path: "https://www.worldcubeassociation.org/results/records", Text: "See official world records"}
	}
	return Present(frequency, drought, improvement)
}

func localRecordTime(l locale.Locale, s string) string {
	if n, ok := strings.CutSuffix(s, " seconds"); ok {
		return l.Text("%s seconds", l.Decimal(n))
	}
	return l.Decimal(s)
}

func recordTime(seconds float64) string {
	if seconds < 60 {
		return fmt.Sprintf("%.2f seconds", seconds)
	}
	minutes := int(seconds / 60)
	return fmt.Sprintf("%d:%05.2f", minutes, seconds-float64(minutes*60))
}

func singleRecordSpan(data *snapshot.Snapshot, start, from, to int, allYears bool) (best, before int32, days int, set, beaten time.Time) {
	var markDate time.Time
	for i := start; i < to; i++ {
		v := data.ResultSingle[i]
		if v <= 0 || best > 0 && v >= best {
			continue
		}
		date := factDate(data.CompetitionDate[data.ResultCompetition[i]])
		if i >= from && best > 0 && markDate.Year() >= firstChartYear {
			if gap := int(date.Sub(markDate).Hours() / 24); gap > days {
				days, set, beaten = gap, markDate, date
			}
		}
		if i < from || allYears && before == 0 {
			before = v
		}
		best, markDate = v, date
	}
	return
}
