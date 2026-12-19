package snapshot

import (
	"math"
	"slices"
)

func (s *Snapshot) BuildRankings(resultEvent []uint8) {
	results := len(s.ResultPerson)
	year := func(result int) int {
		return int(s.CompetitionDate[s.ResultCompetition[result]] / 10000)
	}
	s.FirstYear, s.LastYear = 0, -1
	for i := range results {
		if y := year(i); s.LastYear < 0 {
			s.FirstYear, s.LastYear = y, y
		} else {
			s.FirstYear, s.LastYear = min(s.FirstYear, y), max(s.LastYear, y)
		}
	}

	const none = math.MaxUint64
	best := make([]uint64, len(s.PersonID))
	for i := range best {
		best[i] = none
	}
	var persons []uint32
	var order []uint64
	// best has the entry of the current country of a person, and others the rest.
	type personCountry struct {
		person  uint32
		country uint16
	}
	others := map[personCountry]uint64{}
	type personContinent struct {
		person    uint32
		continent int
	}
	seenWorld := map[uint32]bool{}
	seenContinent := map[personContinent]bool{}

	// Value and result share one number: sorting puts the best value first, and the earliest among equals.
	rank := func(values []int32, from, to int) {
		persons, order = persons[:0], order[:0]
		clear(others)
		clear(seenWorld)
		clear(seenContinent)
		for i := from; i < to; i++ {
			if values[i] <= 0 { // DNF, DNS or no result
				continue
			}
			p := s.ResultPerson[i]
			key := uint64(values[i])<<32 | uint64(i)
			if country := s.ResultCountry[i]; country != s.PersonCountry[p] {
				k := personCountry{p, country}
				if old, ok := others[k]; !ok || key < old {
					others[k] = key
				}
				continue
			}
			if best[p] == none {
				persons = append(persons, p)
			}
			best[p] = min(best[p], key)
		}
		for _, p := range persons {
			order = append(order, best[p])
			best[p] = none
		}
		moved := map[uint32]bool{}
		for k, key := range others {
			order = append(order, key)
			moved[k.person] = true
		}
		slices.Sort(order)
		for _, key := range order {
			result := uint32(key)
			scope := s.ResultCountry[result]
			if p := s.ResultPerson[result]; moved[p] {
				continent := personContinent{p, s.Countries[scope].Continent}
				if seenContinent[continent] {
					scope |= notContinentBest
				}
				if seenWorld[p] {
					scope |= notWorldBest
				}
				seenContinent[continent], seenWorld[p] = true, true
			}
			s.RankingResult = append(s.RankingResult, result)
			s.RankingScope = append(s.RankingScope, scope)
		}
		s.RankingStart = append(s.RankingStart, uint32(len(s.RankingResult)))
	}

	s.RankingStart, s.EventStart = []uint32{0}, []uint32{0}
	s.RankingResult, s.RankingScope = nil, nil
	from := 0
	for event := range s.Events {
		to := from
		for to < results && int(resultEvent[to]) == event {
			to++
		}
		for _, kind := range []Kind{Single, Average} {
			values := s.Values(kind)
			rank(values, from, to)
			// Results are sorted by date, so each year is one range.
			start := from
			for y := s.FirstYear; y <= s.LastYear; y++ {
				end := start
				for end < to && year(end) == y {
					end++
				}
				rank(values, start, end)
				start = end
			}
		}
		from = to
		s.EventStart = append(s.EventStart, uint32(to))
	}
}
