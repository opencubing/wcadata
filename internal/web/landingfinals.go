package web

import (
	"fmt"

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

func landingFinals(data *snapshot.Snapshot, year int) []*chart {
	type firstRound struct {
		in              uint32
		single, average int32
	}
	first := make([]firstRound, len(data.PersonID))
	var swings, failures, leaders []bar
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
			swings = append(swings, signedBar(name, medianChange(changes), "%", formatCount(len(changes))))
		}
		if pairs >= minSample {
			delta := 100 * float64(finalDNF-firstDNF) / float64(pairs)
			failures = append(failures, signedBar(name, delta, " pp", formatCount(firstDNF), formatCount(finalDNF), formatCount(pairs)))
		}
		if contests >= 20 {
			leaders = append(leaders, shareBar(name, repeat, contests))
		}
	}
	lead := factBars("finals-leaders", "How often does the first-round leader win?",
		"Share of competitions where the fastest valid first-round average and fastest valid final average came from the same competitor. One-round contests and ties for the lead in either round are excluded. At least 20 competitions per event.", "blue",
		[]string{"Event", "Leader also won", "Leader wins", "Eligible competitions"}, leadingFacts(leaders))
	if lead != nil {
		lead.Observation = fmt.Sprintf("In %s, the first-round leader also won %s of %s eligible competitions (%s).", leaders[0].Name, leaders[0].Row[0], leaders[0].Row[1], leaders[0].Text)
	}
	change := factBars("finals-pace", "Which events slow down most in the final?",
		"Median percentage change from first round to final among finalists with valid averages in both at the same competition. Positive values mean slower finals. At least 100 paired results per event.", "orange",
		[]string{"Event", "Median time change", "Paired results"}, leadingFacts(swings))
	if change != nil {
		change.Observation = fmt.Sprintf("%s had a median change of %s across %s paired results. This describes the results, not why they changed.", swings[0].Name, swings[0].Text, swings[0].Row[0])
	}
	dnf := factBars("finals-dnf", "Does a valid single get harder to record in finals?",
		"Final-round share with no valid single minus the first-round share for the same finalists. Both rounds must have a valid single or a DNF; no results and DNS are excluded. Changes are in percentage points.", "green",
		[]string{"Event", "Change in DNF share", "First-round DNFs", "Final-round DNFs", "Paired results"}, leadingFacts(failures))
	if dnf != nil {
		dnf.Observation = fmt.Sprintf("In %s, %s finalists had no valid single in the final versus %s of the same group in the first round. There were %s matched pairs.", failures[0].Name, failures[0].Row[1], failures[0].Row[0], failures[0].Row[2])
	}
	return present(lead, change, dnf)
}
