// Package snapshot holds the data the site serves: columns of fixed-size
// integers in one file, mapped into memory and never modified.
package snapshot

import (
	"fmt"
	"time"
)

// Kind selects which value of a result a ranking uses.
type Kind int

const (
	Single Kind = iota
	Average
	kinds
)

// Flags are facts about a result, as a set of bits.
type Flags uint8

const (
	FirstRound Flags = 1 << iota // not set if the only round is the final
	FinalRound
	SingleRecord  // world record when it was set
	AverageRecord // world record when it was set
)

// PersonID is a WCA ID, such as "2007MADE01".
type PersonID [10]byte

type Event struct {
	ID     string
	Name   string
	Format string // "time", "number" or "multi"
}

type Country struct {
	ISO2      string
	Name      string
	Continent int // index in Continents
}

type Continent struct {
	ID   string
	Name string
}

// Snapshot is one WCA export, ready to be queried. Rows of different tables
// refer to each other by index. The slices of an opened snapshot are read-only
// memory that stops being valid after Close.
type Snapshot struct {
	meta

	// Persons, sorted by ID. Names and countries are the current ones.
	PersonID      []PersonID
	PersonName    Strings
	PersonCountry []uint16

	// Competitions, sorted by start date.
	CompetitionID   Strings
	CompetitionName Strings
	CompetitionDate []uint32 // start date as the decimal number YYYYMMDD

	// Results, sorted by event and then by competition. Values keep the
	// encoding of the export, including DNF (-1), DNS (-2) and none (0).
	ResultPerson      []uint32
	ResultCountry     []uint16 // represented at that time
	ResultCompetition []uint32
	ResultSingle      []int32
	ResultAverage     []int32
	ResultFlags       []Flags

	// EventStart is where the results of each event start. It has one more
	// entry than there are events.
	EventStart []uint32

	// Rankings one after another: by event, kind and period. The first period
	// is all time, followed by each year from FirstYear to LastYear.
	RankingStart  []uint32
	RankingResult []uint32
	RankingScope  []uint16

	mapped []byte
}

// meta is the part of the file stored as JSON.
type meta struct {
	ExportDate time.Time
	FirstYear  int
	LastYear   int
	Events     []Event
	Countries  []Country
	Continents []Continent
}

// Strings is a column of text.
type Strings struct {
	start []uint32 // one more than there are strings
	text  []byte
}

// Append adds a string. It must not be used on an opened snapshot.
func (s *Strings) Append(text string) {
	if len(s.start) == 0 {
		s.start = append(s.start, 0)
	}
	s.text = append(s.text, text...)
	s.start = append(s.start, uint32(len(s.text)))
}

func (s *Strings) Len() int { return max(len(s.start)-1, 0) }

// At returns a copy, which stays valid after the snapshot is closed.
func (s *Strings) At(i int) string { return string(s.text[s.start[i]:s.start[i+1]]) }

// Ranking lists the best result of each person for each country they have
// represented, best first. Equal results are in the order they were achieved.
//
// As in the official rankings, a result counts for the country represented at
// that time. Someone who changed country is in the ranking of both, so the
// world and continent rankings must skip the entries that are not their best.
type Ranking struct {
	Result []uint32
	scope  []uint16 // country, and the flags below
}

const (
	notWorldBest     = 1 << 15
	notContinentBest = 1 << 14
	countryMask      = notContinentBest - 1
)

// MaxCountries is how many countries fit in a ranking.
const MaxCountries = countryMask + 1

// Country returns the country of an entry.
func (r Ranking) Country(i int) int { return int(r.scope[i] & countryMask) }

// WorldBest reports whether an entry is the best of its person.
func (r Ranking) WorldBest(i int) bool { return r.scope[i]&notWorldBest == 0 }

// ContinentBest reports whether an entry is the best of its person among the
// countries of the same continent.
func (r Ranking) ContinentBest(i int) bool { return r.scope[i]&notContinentBest == 0 }

// Ranking returns the ranking of an event by index. Year 0 means all time.
func (s *Snapshot) Ranking(event int, kind Kind, year int) (Ranking, error) {
	period := 0
	if year != 0 {
		period = year - s.FirstYear + 1
	}
	if event < 0 || event >= len(s.Events) || kind < 0 || kind >= kinds || period < 0 || period >= s.periods() || year != 0 && period == 0 {
		return Ranking{}, fmt.Errorf("no ranking for event %d, kind %d, year %d", event, kind, year)
	}
	i := (event*int(kinds)+int(kind))*s.periods() + period
	start, end := s.RankingStart[i], s.RankingStart[i+1]
	return Ranking{s.RankingResult[start:end], s.RankingScope[start:end]}, nil
}

// EventResults returns the range of the results of an event by index.
func (s *Snapshot) EventResults(event int) (from, to int) {
	return int(s.EventStart[event]), int(s.EventStart[event+1])
}

// periods is how many rankings each event and kind has.
func (s *Snapshot) periods() int { return s.LastYear - s.FirstYear + 2 }

// Values returns the result column that a kind of ranking uses.
func (s *Snapshot) Values(kind Kind) []int32 {
	if kind == Average {
		return s.ResultAverage
	}
	return s.ResultSingle
}
