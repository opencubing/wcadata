// Package snapshottest builds small made-up snapshots for tests.
package snapshottest

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type Result struct {
	Event, Competition, Person, Single, Average int
	Flags                                       snapshot.Flags
}

// Build makes a snapshot of the results. Persons with an even index are from Aland and the rest from Bland.
func Build(persons int, dates []uint32, results []Result) *snapshot.Snapshot {
	s := &snapshot.Snapshot{CompetitionDate: dates}
	s.ExportDate = time.Date(2022, 6, 15, 0, 0, 0, 0, time.UTC)
	s.Events = []snapshot.Event{{ID: "333", Name: "Cube", Format: "time"}, {ID: "222", Name: "Small", Format: "time"}, {ID: "444", Name: "Failed", Format: "time"}}
	s.Continents = []snapshot.Continent{{Name: "Asia"}, {Name: "North America"}}
	s.Countries = []snapshot.Country{{ISO2: "ES", Name: "Aland"}, {ISO2: "MX", Name: "Bland", Continent: 1}}
	for i := range dates {
		s.CompetitionID.Append(fmt.Sprint("C", i))
		s.CompetitionName.Append("Some")
		s.CompetitionCountry = append(s.CompetitionCountry, 0)
	}
	for i := range persons {
		s.PersonID = append(s.PersonID, snapshot.PersonID([]byte(fmt.Sprintf("2020TE%04d", i))))
		s.PersonName.Append(fmt.Sprint("P", i))
		s.PersonCountry = append(s.PersonCountry, uint16(i%2))
	}
	slices.SortStableFunc(results, func(a, b Result) int {
		return cmp.Or(cmp.Compare(a.Event, b.Event), cmp.Compare(a.Competition, b.Competition))
	})
	var events []uint8
	for _, r := range results {
		events = append(events, uint8(r.Event))
		s.ResultCompetition = append(s.ResultCompetition, uint32(r.Competition))
		s.ResultPerson = append(s.ResultPerson, uint32(r.Person))
		s.ResultCountry = append(s.ResultCountry, uint16(r.Person%2))
		s.ResultSingle = append(s.ResultSingle, int32(r.Single))
		s.ResultAverage = append(s.ResultAverage, int32(r.Average))
		s.ResultFlags = append(s.ResultFlags, r.Flags)
	}
	s.BuildRankings(events)
	return s
}
