package snapshot

import (
	"fmt"
	"time"
)

type Kind int

const (
	Single Kind = iota
	Average
	kinds
)

type Flags uint8

const (
	FirstRound Flags = 1 << iota // not set if the only round is the final
	FinalRound
	SingleRecord  // world record when it was set
	AverageRecord // world record when it was set
)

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

type GenderYear struct {
	Women uint32
	Known uint32
}

// Rows of different tables refer to each other by index. An opened snapshot is read-only memory until Close.
type Snapshot struct {
	meta

	// Sorted by ID, with the current names and countries.
	PersonID      []PersonID
	PersonName    Strings
	PersonCountry []uint16
	PersonDNFs    []uint32

	// Sorted by start date.
	CompetitionID      Strings
	CompetitionName    Strings
	CompetitionDate    []uint32 // YYYYMMDD
	CompetitionCountry []uint16 // where it took place

	// Worldwide totals by year, starting at FirstYear. No gender is stored per person.
	GenderByYear []GenderYear

	// Sorted by event and then by competition, encoded as in the export: DNF is -1, DNS -2 and none 0.
	ResultPerson        []uint32
	ResultCountry       []uint16 // represented at that time
	ResultCompetition   []uint32
	ResultSingle        []int32
	ResultAverage       []int32
	ResultFlags         []Flags
	ResultValidAttempts []uint8

	// One more than there are events.
	EventStart []uint32

	// By event, kind and period: all time first, then each year.
	RankingStart  []uint32
	RankingResult []uint32
	RankingScope  []uint16

	mapped []byte
}

type meta struct {
	ExportDate time.Time
	FirstYear  int
	LastYear   int
	Events     []Event
	Countries  []Country
	Continents []Continent
}

type Strings struct {
	start []uint32 // one more than there are strings
	text  []byte
}

// Not for an opened snapshot.
func (s *Strings) Append(text string) {
	if len(s.start) == 0 {
		s.start = append(s.start, 0)
	}
	s.text = append(s.text, text...)
	s.start = append(s.start, uint32(len(s.text)))
}

func (s *Strings) Len() int { return max(len(s.start)-1, 0) }

// A copy, valid after Close.
func (s *Strings) At(i int) string { return string(s.text[s.start[i]:s.start[i+1]]) }

// Someone who changed country is in the ranking of both, so the world and continent ones must skip the entries that are not their best.
type Ranking struct {
	Result []uint32
	scope  []uint16 // country, and the flags below
}

const (
	notWorldBest     = 1 << 15
	notContinentBest = 1 << 14
	countryMask      = notContinentBest - 1
)

const MaxCountries = countryMask + 1

func (r Ranking) Country(i int) int { return int(r.scope[i] & countryMask) }

func (r Ranking) WorldBest(i int) bool { return r.scope[i]&notWorldBest == 0 }

func (r Ranking) ContinentBest(i int) bool { return r.scope[i]&notContinentBest == 0 }

// Year 0 means all time.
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

func (s *Snapshot) EventResults(event int) (from, to int) {
	return int(s.EventStart[event]), int(s.EventStart[event+1])
}

func (s *Snapshot) periods() int { return s.LastYear - s.FirstYear + 2 }

func (s *Snapshot) Values(kind Kind) []int32 {
	if kind == Average {
		return s.ResultAverage
	}
	return s.ResultSingle
}
