package snapshot

import (
	"fmt"
	"slices"
	"testing"
)

// rankingOf builds a snapshot with one event and one competition, where each
// person has the given results as {person, country, value}. Country 0 and 1 are
// in continent 0, and country 2 in continent 1.
func rankingOf(tb testing.TB, persons int, results [][3]int) (*Snapshot, Ranking) {
	tb.Helper()
	s := &Snapshot{
		PersonID:        make([]PersonID, persons),
		PersonCountry:   make([]uint16, persons),
		CompetitionDate: []uint32{20200101},
	}
	s.Events = []Event{{ID: "333"}}
	s.Countries = []Country{{Continent: 0}, {Continent: 0}, {Continent: 1}}
	s.Continents = make([]Continent, 2)
	for _, r := range results {
		s.ResultPerson = append(s.ResultPerson, uint32(r[0]))
		s.ResultCountry = append(s.ResultCountry, uint16(r[1]))
		s.ResultCompetition = append(s.ResultCompetition, 0)
		s.ResultSingle = append(s.ResultSingle, int32(r[2]))
		s.ResultAverage = append(s.ResultAverage, 0)
	}
	s.BuildRankings(make([]uint8, len(results)))
	ranking, err := s.Ranking(0, Single, 0)
	if err != nil {
		tb.Fatal(err)
	}
	return s, ranking
}

func TestPage(t *testing.T) {
	s, ranking := rankingOf(t, 6, [][3]int{
		{0, 0, 800},
		{1, 1, 900}, {2, 2, 900}, {3, 0, 900},
		// Person 4 changed country twice, once within the continent.
		{4, 2, 950}, {4, 1, 960}, {4, 0, 970},
		{5, 0, 980},
	})
	tests := []struct {
		name          string
		region        Region
		offset, limit int
		want          string // rank:value of each entry
		total         int
	}{
		{"world", Region{}, 0, 10, "[1:800 2:900 2:900 2:900 5:950 6:980]", 6},
		{"continent", InContinent(0), 0, 10, "[1:800 2:900 2:900 4:960 5:980]", 5},
		{"other continent", InContinent(1), 0, 10, "[1:900 2:950]", 2},
		{"country", InCountry(0), 0, 10, "[1:800 2:900 3:970 4:980]", 4},
		{"first page ends in a tie", Region{}, 0, 2, "[1:800 2:900]", 6},
		{"page starts in a tie", Region{}, 2, 3, "[2:900 2:900 5:950]", 6},
		{"tie with another region", InCountry(0), 1, 1, "[2:900]", 4},
		{"last page", Region{}, 4, 4, "[5:950 6:980]", 6},
		{"after the end", Region{}, 6, 4, "[]", 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries, total := s.Page(ranking, Single, tt.region, tt.offset, tt.limit)
			got := []string{}
			for _, e := range entries {
				got = append(got, fmt.Sprintf("%d:%d", e.Rank, s.ResultSingle[e.Result]))
			}
			if fmt.Sprint(got) != tt.want || total != tt.total {
				t.Errorf("got %v of %d, want %s of %d", got, total, tt.want, tt.total)
			}
		})
	}
}

// The largest ranking has about 250,000 persons, and the last page is the
// slowest.
func BenchmarkPage(b *testing.B) {
	const persons = 250_000
	results := make([][3]int, persons)
	for i := range results {
		results[i] = [3]int{i, i % 3, 500 + i/10}
	}
	s, ranking := rankingOf(b, persons, results)
	regions := map[string]Region{"world": {}, "continent": InContinent(0), "country": InCountry(2)}
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for name := range regions {
			if !yield(name) {
				return
			}
		}
	}) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			_, total := s.Page(ranking, Single, regions[name], 0, 0)
			for b.Loop() {
				s.Page(ranking, Single, regions[name], total-100, 100)
			}
		})
	}
}
