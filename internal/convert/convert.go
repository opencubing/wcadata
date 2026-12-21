package convert

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"time"

	"github.com/bryanlundberg/wcadata/internal/export"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

var Tables = []string{"events", "continents", "countries", "persons", "competitions", "results", "result_attempts"}

func Convert(dir string, exportDate time.Time) (*snapshot.Snapshot, error) {
	s := &snapshot.Snapshot{}
	s.ExportDate = exportDate
	countries, err := readCountries(s, dir)
	if err != nil {
		return nil, err
	}
	events, err := readEvents(s, dir)
	if err != nil {
		return nil, err
	}
	persons, genders, err := readPersons(s, dir, countries)
	if err != nil {
		return nil, err
	}
	competitions, err := readCompetitions(s, dir, countries)
	if err != nil {
		return nil, err
	}
	resultEvent, err := readResults(s, dir, countries, events, persons, competitions)
	if err != nil {
		return nil, err
	}
	s.BuildRankings(resultEvent)
	countGenderByYear(s, genders)
	return s, nil
}

func readCountries(s *snapshot.Snapshot, dir string) (map[string]uint16, error) {
	continents := map[string]int{}
	err := export.ReadTable(dir, "continents", []string{"id", "name"}, func(v [][]byte) error {
		continents[string(v[0])] = len(s.Continents)
		s.Continents = append(s.Continents, snapshot.Continent{ID: string(v[0]), Name: string(v[1])})
		return nil
	})
	if err != nil {
		return nil, err
	}

	countries := map[string]uint16{}
	err = export.ReadTable(dir, "countries", []string{"id", "iso2", "name", "continent_id"}, func(v [][]byte) error {
		continent, ok := continents[string(v[3])]
		if !ok {
			return fmt.Errorf("unknown continent %q", v[3])
		}
		if len(s.Countries) == snapshot.MaxCountries {
			return fmt.Errorf("too many countries for their column")
		}
		countries[string(v[0])] = uint16(len(s.Countries))
		s.Countries = append(s.Countries, snapshot.Country{ISO2: string(v[1]), Name: string(v[2]), Continent: continent})
		return nil
	})
	return countries, err
}

func readEvents(s *snapshot.Snapshot, dir string) (map[string]uint8, error) {
	type event struct {
		snapshot.Event
		order int
	}
	var rows []event
	err := export.ReadTable(dir, "events", []string{"id", "name", "format", "rank"}, func(v [][]byte) error {
		order, err := number(v[3])
		if err != nil {
			return err
		}
		if len(rows) > math.MaxUint8 {
			return fmt.Errorf("too many events for their column")
		}
		rows = append(rows, event{snapshot.Event{ID: string(v[0]), Name: string(v[1]), Format: string(v[2])}, order})
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(rows, func(a, b event) int { return cmp.Compare(a.order, b.order) })
	events := map[string]uint8{}
	for i, e := range rows {
		events[e.ID] = uint8(i)
		s.Events = append(s.Events, e.Event)
	}
	return events, nil
}

type gender uint8

const (
	genderUnknown gender = iota
	genderFemale
	genderOtherKnown
)

func readPersons(s *snapshot.Snapshot, dir string, countries map[string]uint16) (map[snapshot.PersonID]uint32, []gender, error) {
	type person struct {
		id      snapshot.PersonID
		name    string
		country uint16
		gender  gender
	}
	var rows []person
	err := export.ReadTable(dir, "persons", []string{"wca_id", "sub_id", "name", "country_id", "gender"}, func(v [][]byte) error {
		if string(v[1]) != "1" { // a former name or country
			return nil
		}
		id, err := personID(v[0])
		if err != nil {
			return err
		}
		country, ok := countries[string(v[3])]
		if !ok {
			return fmt.Errorf("unknown country %q", v[3])
		}
		var g gender
		switch string(v[4]) {
		case "", "NULL":
		case "f":
			g = genderFemale
		case "m", "o":
			g = genderOtherKnown
		default:
			return fmt.Errorf("unknown gender code %q", v[4])
		}
		rows = append(rows, person{id, string(v[2]), country, g})
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	slices.SortFunc(rows, func(a, b person) int { return bytes.Compare(a.id[:], b.id[:]) })

	index := make(map[snapshot.PersonID]uint32, len(rows))
	genders := make([]gender, len(rows))
	for i, p := range rows {
		if _, repeated := index[p.id]; repeated {
			return nil, nil, fmt.Errorf("person %s is repeated", p.id[:])
		}
		index[p.id] = uint32(i)
		s.PersonID = append(s.PersonID, p.id)
		s.PersonName.Append(p.name)
		s.PersonCountry = append(s.PersonCountry, p.country)
		genders[i] = p.gender
	}
	return index, genders, nil
}

func countGenderByYear(s *snapshot.Snapshot, genders []gender) {
	years := s.LastYear - s.FirstYear + 1
	s.GenderByYear = make([]snapshot.GenderYear, years)
	words := (years + 63) / 64
	seen := make([]uint64, len(genders)*words)
	for i, p := range s.ResultPerson {
		g := genders[p]
		if g == genderUnknown {
			continue
		}
		y := int(s.CompetitionDate[s.ResultCompetition[i]]/10000) - s.FirstYear
		word, bit := int(p)*words+y/64, uint64(1)<<(y%64)
		if seen[word]&bit != 0 {
			continue
		}
		seen[word] |= bit
		count := &s.GenderByYear[y]
		count.Known++
		if g == genderFemale {
			count.Women++
		}
	}
}

func readCompetitions(s *snapshot.Snapshot, dir string, countries map[string]uint16) (map[string]uint32, error) {
	type competition struct {
		id, name string
		date     uint32
		country  uint16
	}
	var rows []competition
	err := export.ReadTable(dir, "competitions", []string{"id", "name", "year", "month", "day", "country_id"}, func(v [][]byte) error {
		year, err1 := number(v[2])
		month, err2 := number(v[3])
		day, err3 := number(v[4])
		if err := errors.Join(err1, err2, err3); err != nil {
			return err
		}
		if year < 1900 || year > 2200 || month < 1 || month > 12 || day < 1 || day > 31 {
			return fmt.Errorf("competition %s has the date %d-%d-%d", v[0], year, month, day)
		}
		country, ok := countries[string(v[5])]
		if !ok {
			return fmt.Errorf("unknown country %q", v[5])
		}
		rows = append(rows, competition{string(v[0]), string(v[1]), uint32(year*10000 + month*100 + day), country})
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(rows, func(a, b competition) int {
		return cmp.Or(cmp.Compare(a.date, b.date), cmp.Compare(a.id, b.id))
	})

	index := make(map[string]uint32, len(rows))
	for i, c := range rows {
		index[c.id] = uint32(i)
		s.CompetitionID.Append(c.id)
		s.CompetitionName.Append(c.name)
		s.CompetitionDate = append(s.CompetitionDate, c.date)
		s.CompetitionCountry = append(s.CompetitionCountry, c.country)
	}
	return index, nil
}

func readResults(s *snapshot.Snapshot, dir string, countries map[string]uint16, events map[string]uint8, persons map[snapshot.PersonID]uint32, competitions map[string]uint32) ([]uint8, error) {
	type result struct {
		id                  uint32
		person, competition uint32
		single, average     int32
		country             uint16
		event               uint8
		flags               snapshot.Flags
	}
	var rows []result
	err := export.ReadTable(dir, "results", []string{"person_id", "competition_id", "event_id", "best", "average", "person_country_id", "round_type_id", "regional_single_record", "regional_average_record", "id"}, func(v [][]byte) error {
		id, err := personID(v[0])
		if err != nil {
			return err
		}
		person, ok := persons[id]
		if !ok {
			return fmt.Errorf("unknown person %q", v[0])
		}
		competition, ok := competitions[string(v[1])]
		if !ok {
			return fmt.Errorf("unknown competition %q", v[1])
		}
		event, ok := events[string(v[2])]
		if !ok {
			return fmt.Errorf("unknown event %q", v[2])
		}
		country, ok := countries[string(v[5])]
		if !ok {
			return fmt.Errorf("unknown country %q", v[5])
		}
		single, err1 := number(v[3])
		average, err2 := number(v[4])
		if err := errors.Join(err1, err2); err != nil {
			return err
		}
		flags, err := roundFlags(v[6])
		if err != nil {
			return err
		}
		if string(v[7]) == worldRecord {
			flags |= snapshot.SingleRecord
		}
		if string(v[8]) == worldRecord {
			flags |= snapshot.AverageRecord
		}
		roundID, err := resultID(v[9])
		if err != nil {
			return err
		}
		rows = append(rows, result{roundID, person, competition, int32(single), int32(average), country, event, flags})
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(rows, func(a, b result) int { return cmp.Compare(a.id, b.id) })
	for i := 1; i < len(rows); i++ {
		if rows[i-1].id == rows[i].id {
			return nil, fmt.Errorf("repeated result ID %d", rows[i].id)
		}
	}
	s.PersonDNFs = make([]uint32, len(s.PersonID))
	valid, err := readAttempts(dir, len(rows), func(i int) uint32 { return rows[i].id }, func(i int) {
		s.PersonDNFs[rows[i].person]++
	})
	if err != nil {
		return nil, err
	}

	// A counting sort by event and competition: linear, and stable.
	key := func(r *result) int { return int(r.event)*len(competitions) + int(r.competition) }
	next := make([]uint32, len(events)*len(competitions)+1)
	for i := range rows {
		next[key(&rows[i])+1]++
	}
	for i := 1; i < len(next); i++ {
		next[i] += next[i-1]
	}
	s.ResultPerson = make([]uint32, len(rows))
	s.ResultCountry = make([]uint16, len(rows))
	s.ResultCompetition = make([]uint32, len(rows))
	s.ResultSingle = make([]int32, len(rows))
	s.ResultAverage = make([]int32, len(rows))
	s.ResultFlags = make([]snapshot.Flags, len(rows))
	s.ResultValidAttempts = make([]uint8, len(rows))
	resultEvent := make([]uint8, len(rows))
	for i := range rows {
		r := &rows[i]
		to := next[key(r)]
		next[key(r)]++
		s.ResultPerson[to], s.ResultCountry[to], s.ResultCompetition[to] = r.person, r.country, r.competition
		s.ResultSingle[to], s.ResultAverage[to] = r.single, r.average
		s.ResultFlags[to], resultEvent[to] = r.flags, r.event
		s.ResultValidAttempts[to] = valid[i]
	}
	return resultEvent, nil
}

func resultID(value []byte) (uint32, error) {
	id, err := strconv.ParseUint(string(value), 10, 32)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("invalid result ID %q", value)
	}
	return uint32(id), nil
}

func readAttempts(dir string, results int, idAt func(int) uint32, addDNF func(int)) ([]uint8, error) {
	valid := make([]uint8, results)
	var lastID uint32
	i := 0
	err := export.ReadTable(dir, "result_attempts", []string{"result_id", "value"}, func(v [][]byte) error {
		id, err := resultID(v[0])
		if err != nil {
			return err
		}
		if id != lastID {
			// Attempts normally arrive grouped in result order; look up any out-of-order ID.
			if i < results && idAt(i) < id {
				i++
			}
			if i >= results || idAt(i) != id {
				i = sort.Search(results, func(n int) bool { return idAt(n) >= id })
				if i == results || idAt(i) != id {
					return fmt.Errorf("attempt for unknown result ID %d", id)
				}
			}
			lastID = id
		}
		value, err := number(v[1])
		if err != nil {
			return err
		}
		switch {
		case value == -1:
			addDNF(i)
		case value > 0:
			if valid[i] == math.MaxUint8 {
				return fmt.Errorf("too many valid attempts for result ID %d", id)
			}
			valid[i]++
		}
		return nil
	})
	return valid, err
}

const worldRecord = "WR"

// Rounds with a cutoff have their own identifiers.
func roundFlags(id []byte) (snapshot.Flags, error) {
	switch string(id) {
	case "1", "d":
		return snapshot.FirstRound, nil
	case "f", "c":
		return snapshot.FinalRound, nil
	case "0", "h", "2", "e", "3", "g", "b": // qualification, second, semifinal and B final
		return 0, nil
	}
	return 0, fmt.Errorf("unknown round type %q", id)
}

func personID(v []byte) (snapshot.PersonID, error) {
	var id snapshot.PersonID
	if len(v) != len(id) {
		return id, fmt.Errorf("WCA ID %q does not have %d characters", v, len(id))
	}
	copy(id[:], v)
	return id, nil
}

func number(v []byte) (int, error) {
	n, err := strconv.ParseInt(string(v), 10, 32)
	return int(n), err
}
