package web

import (
	"fmt"
	"slices"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type heatCell struct {
	Text, Detail string
	Tone         int
}

type heatHeading struct{ Name, Icon string }

func eventTogether(data *snapshot.Snapshot, uses []eventUse) (*chart, error) {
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
	c := &chart{Title: "Which events go together?", Color: "orange", Wide: true,
		Note: "Read across a row: among competitors with a valid single in that event, each cell shows the share with a valid single in the column event. The shares can differ when you reverse the two events.",
		Head: []string{"Event"}}
	if slices.ContainsFunc(events, func(e eventPeople) bool { return e.event.ID == "333" }) {
		c.Note += " 3x3x3 is kept as a row but omitted as a column."
	}
	for _, a := range events {
		if a.event.ID != "333" {
			c.Head = append(c.Head, shortEvent(a.event))
			c.HeatHeaders = append(c.HeatHeaders, heatHeading{shortEvent(a.event), a.event.ID})
		}
	}
	members := make([]bool, len(data.PersonID))
	for _, a := range events {
		name, total := shortEvent(a.event), len(a.people)
		for _, p := range a.people {
			members[p] = true
		}
		row := []string{name}
		var cells []heatCell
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
			share := 100 * float64(n) / float64(total)
			text := percent(share, n)
			row = append(row, fmt.Sprintf("%s (%s)", text, formatCount(n)))
			cells = append(cells, heatCell{text, fmt.Sprintf("%s of %s people", formatCount(n), formatCount(total)), min(4, int(share/20))})
		}
		for _, p := range a.people {
			members[p] = false
		}
		c.Heat = append(c.Heat, cells)
		c.Rows = append(c.Rows, append(row, formatCount(total)))
	}
	c.Head = append(c.Head, "People in row")
	return c, nil
}
