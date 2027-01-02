package analysis

import (
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func eventTogether(data *snapshot.Snapshot, uses []eventUse) (*chart.Chart, error) {
	type eventPeople struct {
		event  snapshot.Event
		people []uint32
	}
	var events []eventPeople
	for i, e := range data.Events {
		if uses[i].recent == 0 {
			continue
		}
		r, err := data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return nil, err
		}
		var people []uint32
		for j, result := range r.Result {
			if r.WorldBest(j) {
				people = append(people, data.ResultPerson[result])
			}
		}
		if len(people) > 0 {
			events = append(events, eventPeople{e, people})
		}
	}
	if len(events) < 2 {
		return nil, nil
	}
	type pairRow struct {
		event snapshot.Event
		total int
		count []int
	}
	var rows []pairRow
	var columns []snapshot.Event
	for _, a := range events {
		if a.event.ID != "333" {
			columns = append(columns, a.event)
		}
	}
	has333 := slices.ContainsFunc(events, func(e eventPeople) bool { return e.event.ID == "333" })
	members := make([]bool, len(data.PersonID))
	for _, a := range events {
		for _, p := range a.people {
			members[p] = true
		}
		row := pairRow{event: a.event, total: len(a.people)}
		for _, b := range events {
			if b.event.ID == "333" {
				continue
			}
			n := 0
			for _, p := range b.people {
				if members[p] {
					n++
				}
			}
			row.count = append(row.count, n)
		}
		for _, p := range a.people {
			members[p] = false
		}
		rows = append(rows, row)
	}
	c := chart.Localized(func(l locale.Locale) *chart.Chart {
		c := &chart.Chart{Title: "Which events go together?", Color: "orange", Wide: true,
			Note: l.Text("Read across a row: among competitors with a valid single in that event, each cell shows the share with a valid single in the column event. The shares can differ when you reverse the two events."),
			Head: l.Labels("Event")}
		if has333 {
			c.Note += " " + l.Text("3x3x3 is kept as a row but omitted as a column.")
		}
		for _, e := range columns {
			name := l.Text(ShortEvent(e))
			c.Head = append(c.Head, name)
			c.HeatHeaders = append(c.HeatHeaders, chart.HeatHeading{Name: name, Icon: e.ID})
		}
		c.Head = append(c.Head, l.Text("People in row"))
		for _, pair := range rows {
			row := []string{l.Text(ShortEvent(pair.event))}
			var cells []chart.HeatCell
			for _, n := range pair.count {
				share := 100 * float64(n) / float64(pair.total)
				raw := locale.Percent(share, n)
				row = append(row, fmt.Sprintf("%s (%s)", raw, locale.FormatCount(n)))
				cells = append(cells, chart.HeatCell{Text: l.PercentText(raw), Detail: l.Text("%s of %s people", l.Count(n), l.Count(pair.total)), Tone: min(4, int(share/20))})
			}
			c.Heat = append(c.Heat, cells)
			c.Rows = append(c.Rows, append(row, locale.FormatCount(pair.total)))
		}
		return c
	})
	return c, nil
}
