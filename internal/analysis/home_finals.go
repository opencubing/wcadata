package analysis

import (
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type roundLeader struct {
	person uint32
	time   int32
	tied   bool
}

func (l *roundLeader) consider(person uint32, v int32) {
	if v <= 0 {
		return
	}
	if l.time == 0 || v < l.time {
		*l = roundLeader{person: person, time: v}
	} else if v == l.time && l.person != person {
		l.tied = true
	}
}

func landingFinals(data *snapshot.Snapshot, year int) []*chart.Chart {
	type firstRound struct {
		in              uint32
		single, average int32
	}
	first := make([]firstRound, len(data.PersonID))
	var swings []chart.Spread
	var failures, leaders []chart.Bar
	for e, event := range data.Events {
		if event.Format != "time" {
			continue
		}
		clear(first)
		from, to := yearResultRange(data, e, year)
		var changes []float64
		var pairs, firstDNF, finalDNF, contests, repeat int
		for start := from; start < to; {
			comp, end := data.ResultCompetition[start]+1, start
			var opening, final roundLeader
			for ; end < to && data.ResultCompetition[end]+1 == comp; end++ {
				if data.ResultFlags[end]&snapshot.FirstRound != 0 {
					p, single, average := data.ResultPerson[end], data.ResultSingle[end], data.ResultAverage[end]
					first[p] = firstRound{comp, single, average}
					opening.consider(p, average)
				}
			}
			for r := start; r < end; r++ {
				if data.ResultFlags[r]&snapshot.FinalRound == 0 {
					continue
				}
				p, single, average := data.ResultPerson[r], data.ResultSingle[r], data.ResultAverage[r]
				final.consider(p, average)
				before := first[p]
				if before.in != comp {
					continue
				}
				if average > 0 && before.average > 0 {
					changes = append(changes, 100*float64(average-before.average)/float64(before.average))
				}
				if (before.single > 0 || before.single == -1) && (single > 0 || single == -1) {
					pairs++
					if before.single == -1 {
						firstDNF++
					}
					if single == -1 {
						finalDNF++
					}
				}
			}
			if opening.time > 0 && final.time > 0 && !opening.tied && !final.tied {
				contests++
				if opening.person == final.person {
					repeat++
				}
			}
			start = end
		}
		name := factEvent(event)
		if len(changes) >= minSample {
			swings = append(swings, chart.Summarize(ShortEvent(event), event.ID, changes))
		}
		if pairs >= minSample {
			delta := 100 * float64(finalDNF-firstDNF) / float64(pairs)
			b := signedBar(name, delta, " pp", locale.FormatCount(firstDNF), locale.FormatCount(finalDNF), locale.FormatCount(pairs))
			b.Icon = event.ID
			failures = append(failures, b)
		}
		if contests >= 20 {
			b := shareBar(name, repeat, contests)
			b.Icon = event.ID
			leaders = append(leaders, b)
		}
	}
	lead := localizedFacts("finals-leaders", "How often does the first-round leader win?",
		"Share of competitions where the fastest valid first-round average and fastest valid final average came from the same competitor. One-round contests and ties for the lead in either round are excluded. At least 20 competitions per event.", "blue",
		[]string{"Event", "Leader also won", "Leader wins", "Eligible competitions"}, leadingFacts(leaders), displayShare,
		func(l locale.Locale, bars []chart.Bar) string {
			b := bars[0]
			return l.Text("In %s, the first-round leader also won %s of %s eligible competitions (%s).", b.Name, l.GroupedCount(b.Row[0]), l.GroupedCount(b.Row[1]), b.Text)
		})
	change := finalSpreadChart(swings)
	dnf := localizedFacts("finals-dnf", "Does a valid single get harder to record in finals?",
		"Final-round share with no valid single minus the first-round share for the same finalists. Both rounds must have a valid single or a DNF; no results and DNS are excluded. Changes are in percentage points.", "green",
		[]string{"Event", "Change in DNF share", "First-round DNFs", "Final-round DNFs", "Paired results"}, leadingFacts(failures), nil,
		func(l locale.Locale, bars []chart.Bar) string {
			b := bars[0]
			return l.Text("In %s, %s finalists had no valid single in the final versus %s of the same group in the first round. There were %s matched pairs.",
				b.Name, l.GroupedCount(b.Row[1]), l.GroupedCount(b.Row[0]), l.GroupedCount(b.Row[2]))
		})
	return Present(lead, change, dnf)
}
