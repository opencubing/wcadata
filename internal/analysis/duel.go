package analysis

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	DuelPrefix  = "/level/compare/"
	maxMeetings = 12
)

var rivalColors = [2]string{"rival-0", "rival-1"}

// duel compares two competitors. Without the second one, the page only asks for them.
type Duel struct {
	People                   []ProfileCard
	Query, Error             string
	Choices                  []duelChoice
	Searched                 bool
	Event                    string
	Events                   []Link
	Facts                    []duelFact
	Progress, Gaps, Meetings *chart.Chart
}

type duelChoice struct {
	ProfileCard
	Path string
}

type duelFact struct {
	Name   string
	Values [2]string
}

func (d *Duel) Title() string {
	if len(d.People) == 1 {
		return d.People[0].Name
	}
	return d.People[0].Name + " – " + d.People[1].Name
}

func (d *Duel) Charts() []*chart.Chart { return Present(d.Progress, d.Meetings, d.Gaps) }

func DuelPath(first, second string) string { return DuelPrefix + first + "/" + second }

func (p *ProfileIndex) DuelStart(person int) *Duel {
	d := &Duel{People: []ProfileCard{p.Person(person)}}
	entries, _ := p.sharedEntries(person, false)
	for _, e := range entries {
		d.Choices = append(d.Choices, p.DuelChoice(person, int(e.person)))
	}
	return d
}

func (p *ProfileIndex) DuelChoice(person, other int) duelChoice {
	card := p.Person(other)
	return duelChoice{card, DuelPath(string(p.Data.PersonID[person][:]), card.ID)}
}

func (p *ProfileIndex) personRows(person int) []uint32 {
	return p.rows[p.start[person]:p.start[person+1]]
}

func (p *ProfileIndex) Duel(people [2]int, eventID string, l locale.Locale) (*Duel, bool) {
	data := p.Data
	var rows [2][]uint32
	var best [2][][2]int32
	var facts [2][]profileFact
	d := &Duel{}
	for i, person := range people {
		rows[i] = p.personRows(person)
		best[i] = p.bests(rows[i])
		facts[i], _ = p.career(rows[i], best[i], l)
		d.People = append(d.People, p.Person(person))
	}
	if len(facts[0]) == len(facts[1]) {
		for i, f := range facts[0] {
			d.Facts = append(d.Facts, duelFact{f.Name, [2]string{f.Value, facts[1][i].Value}})
		}
	}
	path := DuelPath(d.People[0].ID, d.People[1].ID)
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
		d.Events = append(d.Events, Link{Path: path + "/" + e.ID + "#event-view", Text: cmp.Or(ShortNames[e.ID], ShortEvent(e)), Title: e.Name, Current: i == selected})
	}
	names := [2]string{locale.WithoutLocalName(d.People[0].Name), locale.WithoutLocalName(d.People[1].Name)}
	if selected >= 0 {
		e, kind := data.Events[selected], kinds[selected]
		visits := [2][]profileVisit{p.visits(rows[0], selected, kind), p.visits(rows[1], selected, kind)}
		d.Event = ShortEvent(e)
		d.Progress = duelProgress(e, kind, visits, names, l)
		d.Meetings = duelMeetings(data, e, kind, visits, names, l)
		d.Gaps = duelGaps(data, common, kinds, best, names, l)
	}
	for _, c := range d.Charts() {
		c.Subject = chart.Subject{Person: names[0] + " – " + names[1], Event: d.Event}
		if c == d.Gaps {
			c.Subject.Event = ""
		}
		c.CSVPath = CSVPath(l, "/chart-data"+path+"/"+c.Name+".csv")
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

func rivalLegend(names [2]string) []chart.Legend {
	return []chart.Legend{{Color: rivalColors[0], Name: names[0]}, {Color: rivalColors[1], Name: names[1]}}
}

func duelProgress(e snapshot.Event, kind snapshot.Kind, visits [2][]profileVisit, names [2]string, l locale.Locale) *chart.Chart {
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
	var all []chart.Series
	for i, name := range names {
		s, record, next := chart.NewSeries(name, last-first+1), int32(0), 0
		for year := int(visits[i][0].date / 10000); year <= int(visits[i][len(visits[i])-1].date/10000); year++ {
			for ; next < len(visits[i]) && int(visits[i][next].date/10000) == year; next++ {
				record = bestResult(record, visits[i][next].result)
			}
			s.Values[year-first] = raw.Value(float64(record))
		}
		all = append(all, s)
	}
	years := yearNames(first, last-first+1)
	c := chart.SizedLines("How did their bests move?",
		l.Text("The best %s of each one at the end of each year, in %s. Lower is better. Each line ends in the year of the last valid result.", l.Text(KindName(kind)), l.Text(raw.Name)),
		"", years, all, chart.LocalScale(l, raw), chart.WideWidth, chart.WideHeight, true)
	c.SetSeriesRows(all, raw.Text)
	c.ColorLines(rivalLegend(names))
	c.YearLabels(first)
	c.Wide, c.ID, c.Name = true, "progress", "progress-"+e.ID
	c.Head[0] = l.Text("Year")
	return c
}

func duelMeetings(data *snapshot.Snapshot, e snapshot.Event, kind snapshot.Kind, visits [2][]profileVisit, names [2]string, l locale.Locale) *chart.Chart {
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
	low, high := s.Value(float64(fastest)), s.Value(float64(slowest))
	step := s.Step(high - low)
	low, high = math.Floor(low/step)*step, math.Ceil(high/step)*step
	if low == high {
		high += step
	}
	rows := make([]chart.DotRow, len(meetings))
	for i, m := range meetings {
		a, b := s.Value(float64(m.result)), s.Value(float64(m.other))
		date := profileVisit{date: m.date}
		rows[i] = chart.DotRow{Name: data.CompetitionName.At(int(m.competition)), From: b, To: a, Text: l.Decimal(s.Text(math.Abs(a - b))),
			Tip: []string{names[0] + ": " + profileResult(l, e, kind, m.result), names[1] + ": " + profileResult(l, e, kind, m.other), localProfileDate(l, m.date, "Jan 2, 2006")},
			Row: []string{date.dateText("2006-01-02"), profileCSVResult(l, e, kind, m.result), profileCSVResult(l, e, kind, m.other)}}
	}
	c := chart.DotRows("Who did better when they met?",
		l.Text("The best %s of each one at the last competitions where both have a valid result in this event, up to %d, latest first, in %s. The number is the difference. Lower is better.", l.Text(KindName(kind)), maxMeetings, l.Text(s.Name)),
		rows, low, high, step, func(v float64) string { return l.Decimal(s.Axis(v)) }, rivalLegend(names))
	c.Observation = l.Text("Competitions with a result from both: %s. %s did better at %s, %s at %s.",
		l.Count(total), names[0], l.Count(wins[0]), names[1], l.Count(wins[1]))
	c.ID, c.Name = "meetings", "meetings-"+e.ID
	c.Head = append(l.Labels("Competition", "Difference", "Competition start"), names[0], names[1])
	for i, r := range rows {
		c.Rows[i][1] = s.Text(math.Abs(r.To - r.From))
	}
	return c
}

func duelGaps(data *snapshot.Snapshot, events []int, kinds []snapshot.Kind, best [2][][2]int32, names [2]string, l locale.Locale) *chart.Chart {
	if len(events) < 2 {
		return nil
	}
	rows, winners := make([]chart.DotRow, len(events)), make([]string, len(events))
	var wins [2]int
	highest := 0.0
	for i, event := range events {
		e, kind := data.Events[event], kinds[event]
		a, b := best[0][event][kind], best[1][event][kind]
		gap := 100 * (1 - float64(min(a, b))/float64(max(a, b)))
		highest = max(highest, gap)
		text := fmt.Sprintf("%.1f%%", gap)
		r := chart.DotRow{Name: l.Text(ShortEvent(e)), Icon: e.ID, To: gap, Text: l.PercentText(text)}
		csvWinner := ""
		switch {
		case a < b:
			r.To, winners[i], csvWinner = -gap, rivalColors[0], names[0]
			wins[0]++
		case b < a:
			winners[i], csvWinner = rivalColors[1], names[1]
			wins[1]++
		}
		r.Tip = []string{names[0] + ": " + profileResult(l, e, kind, a), names[1] + ": " + profileResult(l, e, kind, b), l.Text("Best %s", l.Text(KindName(kind)))}
		r.Row = []string{text, csvWinner, l.Text(KindName(kind)), profileCSVResult(l, e, kind, a), profileCSVResult(l, e, kind, b)}
		rows[i] = r
	}
	step := chart.AxisStep(highest)
	top := chart.AxisTop(highest*1.25, step) // room for the numbers on the left
	c := chart.DotRows("Who is ahead in each event?",
		l.Text("How much lower the best average of the one ahead is, as a percentage of the other's, or the best single if either has no average. %s is ahead to the left of zero and %s to the right. Multi-Blind is left out, because its results are not times.", names[0], names[1]),
		rows, -top, top, step, func(v float64) string { return l.PercentText(fmt.Sprintf("%g%%", chart.Round(math.Abs(v)))) }, rivalLegend(names))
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
