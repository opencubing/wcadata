package convert

import (
	"errors"
	"fmt"

	"github.com/bryanlundberg/wcadata/internal/export"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// RankTables are the export tables that CheckRanks reads, by snapshot.Kind.
var RankTables = []string{"ranks_single", "ranks_average"}

// place is a position in the all-time rankings. The continent and country are
// the current ones of the person, and their rank is 0 without a result for them.
type place struct{ value, world, continent, country int }

// CheckRanks compares the all-time rankings of a snapshot with the official
// ones: value, world, continent and country rank of each person and event. It
// returns how many entries it compared and a description of each difference.
func CheckRanks(dir string, s *snapshot.Snapshot) (compared int, differences []string, err error) {
	events := map[string]int{}
	for i, e := range s.Events {
		events[e.ID] = i
	}
	for kind, table := range RankTables {
		ours := make([]map[snapshot.PersonID]place, len(s.Events))
		for event := range s.Events {
			if ours[event], err = places(s, event, snapshot.Kind(kind)); err != nil {
				return 0, nil, err
			}
		}
		columns := []string{"person_id", "event_id", "best", "world_rank", "continent_rank", "country_rank"}
		err := export.ReadTable(dir, table, columns, func(v [][]byte) error {
			id, err := personID(v[0])
			if err != nil {
				return err
			}
			event, ok := events[string(v[1])]
			if !ok {
				return fmt.Errorf("unknown event %q", v[1])
			}
			var official place
			var errs [4]error
			for i, p := range []*int{&official.value, &official.world, &official.continent, &official.country} {
				*p, errs[i] = number(v[2+i])
			}
			if err := errors.Join(errs[:]...); err != nil {
				return err
			}
			compared++
			if got, ok := ours[event][id]; !ok {
				differences = append(differences, fmt.Sprintf("%s %s %s: missing, official %+v", table, v[1], id[:], official))
			} else if got != official {
				differences = append(differences, fmt.Sprintf("%s %s %s: got %+v, official %+v", table, v[1], id[:], got, official))
			}
			delete(ours[event], id)
			return nil
		})
		if err != nil {
			return 0, nil, err
		}
		for event, left := range ours {
			for id, p := range left {
				differences = append(differences, fmt.Sprintf("%s %s %s: got %+v, not in the official ranking", table, s.Events[event].ID, id[:], p))
			}
		}
	}
	return compared, differences, nil
}

// places numbers an all-time ranking. Equal values share a place.
func places(s *snapshot.Snapshot, event int, kind snapshot.Kind) (map[snapshot.PersonID]place, error) {
	ranking, err := s.Ranking(event, kind, 0)
	if err != nil {
		return nil, err
	}
	type counter struct{ seen, value, rank int }
	count := func(c *counter, value int) int {
		c.seen++
		if c.seen == 1 || value != c.value {
			c.value, c.rank = value, c.seen
		}
		return c.rank
	}
	var world counter
	continents := make([]counter, len(s.Continents))
	countries := make([]counter, len(s.Countries))
	out := make(map[snapshot.PersonID]place, len(ranking.Result))
	for i, result := range ranking.Result {
		value := int(s.Values(kind)[result])
		person := s.ResultPerson[result]
		current := int(s.PersonCountry[person])
		p := out[s.PersonID[person]]
		if ranking.WorldBest(i) {
			p.value, p.world = value, count(&world, value)
		}
		country := ranking.Country(i)
		continent := s.Countries[country].Continent
		if ranking.ContinentBest(i) {
			if rank := count(&continents[continent], value); continent == s.Countries[current].Continent {
				p.continent = rank
			}
		}
		if rank := count(&countries[country], value); country == current {
			p.country = rank
		}
		out[s.PersonID[person]] = p
	}
	return out, nil
}
