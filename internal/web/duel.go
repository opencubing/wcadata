package web

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	duelPrefix  = "/level/compare/"
	maxMeetings = 12
)

var rivalColors = [2]string{"rival-0", "rival-1"}

// duel compares two competitors. Without the second one, the page only asks for them.
type duel struct {
	People                   []profileCard
	Query, Error             string
	Choices                  []duelChoice
	Searched                 bool
	Event                    string
	Events                   []link
	Facts                    []duelFact
	Progress, Gaps, Meetings *chart
}

type duelChoice struct {
	profileCard
	Path string
}

type duelFact struct {
	Name   string
	Values [2]string
}

func (d *duel) title() string {
	if len(d.People) == 1 {
		return d.People[0].Name
	}
	return d.People[0].Name + " – " + d.People[1].Name
}

func (d *duel) charts() []*chart { return present(d.Progress, d.Meetings, d.Gaps) }

func duelPath(first, second string) string { return duelPrefix + first + "/" + second }

func (p *profileIndex) duelStart(person int) *duel {
	d := &duel{People: []profileCard{p.person(person)}}
	entries, _ := p.sharedEntries(person, false)
	for _, e := range entries {
		d.Choices = append(d.Choices, p.duelChoice(person, int(e.person)))
	}
	return d
}

func (p *profileIndex) duelChoice(person, other int) duelChoice {
	card := p.person(other)
	return duelChoice{card, duelPath(string(p.data.PersonID[person][:]), card.ID)}
}

func (p *profileIndex) personRows(person int) []uint32 {
	return p.rows[p.start[person]:p.start[person+1]]
}

func (p *profileIndex) duel(people [2]int, eventID string, l locale.Locale) (*duel, bool) {
	data := p.data
	var rows [2][]uint32
	var best [2][][2]int32
	var facts [2][]profileFact
	d := &duel{}
	for i, person := range people {
		rows[i] = p.personRows(person)
		best[i] = p.bests(rows[i])
		facts[i], _ = p.career(rows[i], best[i], l)
		d.People = append(d.People, p.person(person))
	}
	if len(facts[0]) == len(facts[1]) {
		for i, f := range facts[0] {
			d.Facts = append(d.Facts, duelFact{f.Name, [2]string{f.Value, facts[1][i].Value}})
		}
	}
	path := duelPath(d.People[0].ID, d.People[1].ID)
	kinds := make([]snapshot.Kind, len(data.Events))
	var common []int
	for i, e := range data.Events {
		kind, ok := commonKind(best[0][i], best[1][i])
		if !ok || e.Format == "multi" {
			continue
		}
		kinds[i], common = kind, append(common, i)
	}
	selected := -1
	for _, i := range common {
		if id := data.Events[i].ID; id == eventID || eventID == "" && (selected < 0 || id == "333") {
			selected = i
		}
	}
	if eventID != "" && selected < 0 {
		return nil, false
	}
	for _, i := range common {
		e := data.Events[i]
		d.Events = append(d.Events, link{Path: path + "/" + e.ID + "#event-view", Text: cmp.Or(shortNames[e.ID], shortEvent(e)), Title: e.Name, Current: i == selected})
	}
	names := [2]string{withoutLocalName(d.People[0].Name), withoutLocalName(d.People[1].Name)}
	if selected >= 0 {
		e, kind := data.Events[selected], kinds[selected]
		visits := [2][]profileVisit{p.visits(rows[0], selected, kind), p.visits(rows[1], selected, kind)}
		d.Event = shortEvent(e)
		d.Progress = duelProgress(e, kind, visits, names, l)
		d.Meetings = duelMeetings(data, e, kind, visits, names, l)
		d.Gaps = duelGaps(data, common, kinds, best, names, l)
	}
	for _, c := range d.charts() {
		c.Subject = subject{Person: names[0] + " – " + names[1], Event: d.Event}
		if c == d.Gaps {
			c.Subject.Event = ""
		}
		c.CSVPath = csvPath(l, "/chart-data"+path+"/"+c.Name+".csv")
	}
	return d, true
}

// commonKind is the average when both have one.
func commonKind(a, b [2]int32) (snapshot.Kind, bool) {
	for _, kind := range []snapshot.Kind{snapshot.Average, snapshot.Single} {
		if a[kind] > 0 && b[kind] > 0 {
			return kind, true
		}
	}
	return 0, false
}

func rivalLegend(names [2]string) []legend {
	return []legend{{rivalColors[0], names[0]}, {rivalColors[1], names[1]}}
}

func duelProgress(e snapshot.Event, kind snapshot.Kind, visits [2][]profileVisit, names [2]string, l locale.Locale) *chart {
	first, last, slowest := math.MaxInt, 0, int32(0)
	for _, all := range visits {
		first, last = min(first, int(all[0].date/10000)), max(last, int(all[len(all)-1].date/10000))
		for _, v := range all {
			slowest = max(slowest, v.result)
		}
	}
	if first == last {
		return nil
	}
	raw := scaleOf(e, kind, float64(slowest))
	var all []series
	for i, name := range names {
		s, record, next := newSeries(name, last-first+1), int32(0), 0
		for year := int(visits[i][0].date / 10000); year <= int(visits[i][len(visits[i])-1].date/10000); year++ {
			for ; next < len(visits[i]) && int(visits[i][next].date/10000) == year; next++ {
				record = bestResult(record, visits[i][next].result)
			}
			s.values[year-first] = raw.value(float64(record))
		}
		all = append(all, s)
	}
	years := yearNames(first, last-first+1)
	c := linesChart("How did their bests move?",
		l.Text("The best %s of each one at the end of each year, in %s. Lower is better. Each line ends in the year of the last valid result.", l.Text(kindName(kind)), l.Text(raw.name)),
		"", years, all, localScale(l, raw), analysisWidth, wideHeight, true)
	c.setSeriesRows(all, raw.text)
	c.colorLines(rivalLegend(names))
	c.yearLabels(first)
	c.Wide, c.ID, c.Name = true, "progress", "progress-"+e.ID
	c.Head[0] = l.Text("Year")
	return c
}

func duelMeetings(data *snapshot.Snapshot, e snapshot.Event, kind snapshot.Kind, visits [2][]profileVisit, names [2]string, l locale.Locale) *chart {
	other := make(map[uint32]int32, len(visits[1]))
	for _, v := range visits[1] {
		other[v.competition] = v.result
	}
	type meeting struct {
		profileVisit
		other int32
	}
	var meetings []meeting
	var wins [2]int
	for _, v := range visits[0] {
		result, ok := other[v.competition]
		if !ok {
			continue
		}
		meetings = append(meetings, meeting{v, result})
		if v.result < result {
			wins[0]++
		} else if result < v.result {
			wins[1]++
		}
	}
	if len(meetings) == 0 {
		return nil
	}
	total := len(meetings)
	meetings = meetings[max(0, total-maxMeetings):]
	slices.Reverse(meetings)
	fastest, slowest := int32(math.MaxInt32), int32(0)
	for _, m := range meetings {
		fastest, slowest = min(fastest, m.result, m.other), max(slowest, m.result, m.other)
	}
	s := scaleOf(e, kind, float64(slowest))
	low, high := s.value(float64(fastest)), s.value(float64(slowest))
	step := s.step(high - low)
	low, high = math.Floor(low/step)*step, math.Ceil(high/step)*step
	if low == high {
		high += step
	}
	rows := make([]dotRow, len(meetings))
	for i, m := range meetings {
		a, b := s.value(float64(m.result)), s.value(float64(m.other))
		date := profileVisit{date: m.date}
		rows[i] = dotRow{name: data.CompetitionName.At(int(m.competition)), from: b, to: a, text: l.Decimal(s.text(math.Abs(a - b))),
			tip: []string{names[0] + ": " + profileResult(l, e, kind, m.result), names[1] + ": " + profileResult(l, e, kind, m.other), localProfileDate(l, m.date, "Jan 2, 2006")},
			row: []string{date.dateText("2006-01-02"), profileCSVResult(l, e, kind, m.result), profileCSVResult(l, e, kind, m.other)}}
	}
	c := dotChart("Who did better when they met?",
		l.Text("The best %s of each one at the last competitions where both have a valid result in this event, up to %d, latest first, in %s. The number is the difference. Lower is better.", l.Text(kindName(kind)), maxMeetings, l.Text(s.name)),
		rows, low, high, step, func(v float64) string { return l.Decimal(s.axis(v)) }, rivalLegend(names))
	c.Observation = l.Text("Competitions with a result from both: %s. %s did better at %s, %s at %s.",
		l.Count(total), names[0], l.Count(wins[0]), names[1], l.Count(wins[1]))
	c.ID, c.Name = "meetings", "meetings-"+e.ID
	c.Head = append(l.Labels("Competition", "Difference", "Competition start"), names[0], names[1])
	for i, r := range rows {
		c.Rows[i][1] = s.text(math.Abs(r.to - r.from))
	}
	return c
}

func duelGaps(data *snapshot.Snapshot, events []int, kinds []snapshot.Kind, best [2][][2]int32, names [2]string, l locale.Locale) *chart {
	if len(events) < 2 {
		return nil
	}
	rows, winners := make([]dotRow, len(events)), make([]string, len(events))
	var wins [2]int
	highest := 0.0
	for i, event := range events {
		e, kind := data.Events[event], kinds[event]
		a, b := best[0][event][kind], best[1][event][kind]
		gap := 100 * (1 - float64(min(a, b))/float64(max(a, b)))
		highest = max(highest, gap)
		text := fmt.Sprintf("%.1f%%", gap)
		r := dotRow{name: l.Text(shortEvent(e)), icon: e.ID, to: gap, text: l.PercentText(text)}
		csvWinner := ""
		switch {
		case a < b:
			r.to, winners[i], csvWinner = -gap, rivalColors[0], names[0]
			wins[0]++
		case b < a:
			winners[i], csvWinner = rivalColors[1], names[1]
			wins[1]++
		}
		r.tip = []string{names[0] + ": " + profileResult(l, e, kind, a), names[1] + ": " + profileResult(l, e, kind, b), l.Text("Best %s", l.Text(kindName(kind)))}
		r.row = []string{text, csvWinner, l.Text(kindName(kind)), profileCSVResult(l, e, kind, a), profileCSVResult(l, e, kind, b)}
		rows[i] = r
	}
	step := axisStep(highest)
	top := axisTop(highest*1.25, step) // room for the numbers on the left
	c := dotChart("Who is ahead in each event?",
		l.Text("How much lower the best average of the one ahead is, as a percentage of the other's, or the best single if either has no average. %s is ahead to the left of zero and %s to the right. Multi-Blind is left out, because its results are not times.", names[0], names[1]),
		rows, -top, top, step, func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", round(math.Abs(v)))) }, rivalLegend(names))
	for i := range c.Intervals {
		c.Intervals[i].StartColor, c.Intervals[i].Color = "", winners[i]
	}
	for i := range c.Rows {
		c.Rows[i] = slices.Delete(c.Rows[i], 1, 2)
	}
	c.Observation = l.Text("Events with a result from both: %s. %s is ahead in %s and %s in %s.",
		l.Count(len(events)), names[0], l.Count(wins[0]), names[1], l.Count(wins[1]))
	c.ID, c.Name = "events", "events"
	c.Head = append(l.Labels("Event", "Difference", "Ahead", "Result type"), names[0], names[1])
	return c
}
