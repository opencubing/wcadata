package snapshottest

import (
	"fmt"
	"slices"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// Asia has 120 people in three countries, and North America 120 in one.
func Continents() *snapshot.Snapshot {
	var results []Result
	for p := range 240 {
		results = append(results, Result{0, 0, p, 1000 + p, 1000 + p, 0})
	}
	results = append(results, Result{0, 1, 0, -1, -1, 0}, Result{1, 1, 1, 400, 500, 0}, Result{1, 1, 2, 900, -1, 0}, Result{1, 1, 4, 900, 1000, 0}, Result{1, 1, 6, 900, 1000, 0})
	s := Build(240, []uint32{20210101, 20220101}, results)
	s.Countries = append(s.Countries, snapshot.Country{ISO2: "JP", Name: "Cland"}, snapshot.Country{ISO2: "KR", Name: "Dland"})
	move := func(person int) uint16 {
		if country := s.PersonCountry[person]; country == 0 {
			return []uint16{0, 2, 3}[person/2%3]
		}
		return 1
	}
	for r, p := range s.ResultPerson {
		s.ResultCountry[r] = move(int(p))
	}
	for p := range s.PersonCountry {
		s.PersonCountry[p] = move(p)
	}
	s.PersonCountry[0] = 1 // changed continent after setting the best result of Asia
	var events []uint8
	for e := range s.Events {
		from, to := s.EventResults(e)
		events = append(events, slices.Repeat([]uint8{uint8(e)}, to-from)...)
	}
	s.BuildRankings(events)
	return s
}

func Pages() *snapshot.Snapshot {
	var results []Result
	for p := range 40 {
		results = append(results,
			Result{0, 1, p, 1000 + 10*p, 1100 + 10*p, 0},
			Result{1, 1, p, 25 + p/10, 0, 0},
			// From 10 points down to 7, in ten minutes.
			Result{2, 1, p, (89+p/10)*10_000_000 + 600*100, 0, 0},
			Result{3, 0, p, 100, 0, 0})
	}
	s := Build(40, []uint32{20200101, 20220101}, results)
	s.Events = []snapshot.Event{
		{ID: "333", Name: "3x3x3 Cube", Format: "time"}, {ID: "333fm", Name: "3x3x3 Fewest Moves", Format: "number"},
		{ID: "333mbf", Name: "3x3x3 Multi-Blind", Format: "multi"}, {ID: "magic", Name: "Magic", Format: "time"},
	}
	var events []uint8
	for e := range uint8(4) {
		for range 40 {
			events = append(events, e)
		}
	}
	s.BuildRankings(events)
	return s
}

func Profiles() *snapshot.Snapshot {
	dates := []uint32{20200103, 20200116, 20220309}
	results := []Result{
		{0, 0, 0, 950, 1200, 0},
		{0, 0, 0, 960, 1250, 0},
		{0, 0, 0, 900, -1, 0},
		{1, 0, 0, 400, 500, 0},
		{0, 1, 0, -2, 0, 0},
		{0, 2, 0, 800, 1000, 0},
		{0, 2, 1, 900, 1000, 0},
		{0, 2, 2, 1100, 1400, 0},
		{1, 0, 1, -1, 0, 0},
		{1, 2, 1, 600, 700, 0},
		{1, 0, 32, -1, 0, 0},
	}
	for p := 3; p < 32; p++ {
		results = append(results, Result{0, 2, p, 1200 + p*10, 1500 + p*10, 0})
	}
	s := Build(34, dates, results)
	for i := range s.PersonID {
		s.PersonID[i] = snapshot.PersonID([]byte(fmt.Sprintf("2020TEST%02d", i+1)))
	}
	s.ExportDate = time.Date(2022, time.June, 1, 0, 0, 0, 0, time.UTC)
	return s
}

func Ranges() *snapshot.Snapshot {
	var results []Result
	for p := range 100 {
		results = append(results, Result{0, 0, p, 1000, 1000, 0})
		if p < 80 {
			results = append(results, Result{0, 1, p, 900, 900, 0})
		}
		results = append(results, Result{0, 1, 100 + p, 1200, 1200, 0})
	}
	results = append(results, Result{0, 2, 0, 800, 800, 0}, Result{0, 2, 200, 1600, 1600, 0}, Result{0, 2, 201, -1, -2, 0})
	s := Build(202, []uint32{20240101, 20250101, 20260101}, results)
	s.ExportDate = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	return s
}

// 150 persons of Aland with 3x3x3 singles, all equal from the 100th on, and one of Cland with multi-blind.
func Small() *snapshot.Snapshot {
	s := &snapshot.Snapshot{CompetitionDate: []uint32{20201231, 20220105}}
	s.ExportDate = time.Date(2022, 3, 4, 5, 6, 7, 0, time.UTC)
	s.Events = []snapshot.Event{
		{ID: "333", Name: "3x3x3 Cube", Format: "time"},
		{ID: "333mbf", Name: "Multi", Format: "multi"},
		{ID: "unused", Name: "Unused", Format: "time"},
	}
	s.Continents = []snapshot.Continent{{Name: "Far East"}, {Name: "West"}}
	s.Countries = []snapshot.Country{{ISO2: "AA", Name: "Aland"}, {ISO2: "CC", Name: "Cland", Continent: 1}, {ISO2: "NN", Name: "Nobody"}}
	for i, name := range []string{"First", "Second"} {
		s.CompetitionID.Append(fmt.Sprintf("C%d", i+1))
		s.CompetitionName.Append(name)
	}
	var events []uint8
	add := func(name string, country, competition, single, average int, event uint8) {
		person := len(s.PersonID)
		s.PersonID = append(s.PersonID, snapshot.PersonID([]byte(fmt.Sprintf("2020TEST%02d", person%100))))
		s.PersonName.Append(name)
		s.PersonCountry = append(s.PersonCountry, uint16(country))
		s.ResultPerson = append(s.ResultPerson, uint32(person))
		s.ResultCountry = append(s.ResultCountry, uint16(country))
		s.ResultCompetition = append(s.ResultCompetition, uint32(competition))
		s.ResultSingle = append(s.ResultSingle, int32(single))
		s.ResultAverage = append(s.ResultAverage, int32(average))
		s.ResultFlags = append(s.ResultFlags, 0)
		events = append(events, event)
	}
	add("<b>Ann</b>", 0, 0, 900, 1000, 0)
	for i := 1; i < 150; i++ {
		add(fmt.Sprintf("Person %d", i), 0, 0, 1000+min(i, 99), 0, 0)
	}
	add("Cat", 1, 1, 970360001, 0, 1)
	s.BuildRankings(events)
	return s
}

// One second more per person, from 10 seconds in Aland and 12 in Bland. Too few people in Cland, and nobody finished in Dland.
func Countries() *snapshot.Snapshot {
	s := Small()
	s = &snapshot.Snapshot{CompetitionDate: s.CompetitionDate, CompetitionID: s.CompetitionID, CompetitionName: s.CompetitionName}
	s.ExportDate = time.Date(2022, 3, 4, 5, 6, 7, 0, time.UTC)
	s.Events = []snapshot.Event{{ID: "333", Name: "3x3x3 Cube", Format: "time"}, {ID: "333fm", Name: "Moves", Format: "number"}}
	s.Continents = []snapshot.Continent{{Name: "Asia"}, {Name: "North America"}}
	s.Countries = []snapshot.Country{{Name: "Aland"}, {Name: "Bland", Continent: 1}, {Name: "Cland"}, {Name: "Dland"}}
	var events []uint8
	for event := range 2 {
		for country, people := range []int{12, 10, 9, 10} {
			for i := range people {
				person := len(s.PersonID)
				s.PersonID = append(s.PersonID, snapshot.PersonID([]byte(fmt.Sprintf("2020TEST%02d", person%100))))
				s.PersonName.Append("Someone")
				s.PersonCountry = append(s.PersonCountry, uint16(country))
				single, average := 1000+200*country+100*i, 6000+3000*country+100*i
				if event == 1 {
					single, average = 20+i, 0
				}
				if country == 3 {
					single, average = -1, -1
				}
				s.ResultPerson = append(s.ResultPerson, uint32(person))
				s.ResultCountry = append(s.ResultCountry, uint16(country))
				s.ResultCompetition = append(s.ResultCompetition, 0)
				s.ResultSingle = append(s.ResultSingle, int32(single))
				s.ResultAverage = append(s.ResultAverage, int32(average))
				s.ResultFlags = append(s.ResultFlags, 0)
				events = append(events, uint8(event))
			}
		}
	}
	s.BuildRankings(events)
	return s
}
