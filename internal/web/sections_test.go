package web

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type testResult struct {
	event, competition, person, single, average int
	flags                                       snapshot.Flags
}

// sectionsSnapshot is exported on June 15, 2022. Persons with an even index are
// from Aland and the rest from Bland.
func sectionsSnapshot(persons int, dates []uint32, results []testResult) *snapshot.Snapshot {
	s := &snapshot.Snapshot{CompetitionDate: dates}
	s.ExportDate = time.Date(2022, 6, 15, 0, 0, 0, 0, time.UTC)
	s.Events = []snapshot.Event{{ID: "333", Name: "Cube", Format: "time"}, {ID: "222", Name: "Small", Format: "time"}, {ID: "444", Name: "Failed", Format: "time"}}
	s.Continents = []snapshot.Continent{{Name: "Asia"}, {Name: "North America"}}
	s.Countries = []snapshot.Country{{Name: "Aland"}, {Name: "Bland", Continent: 1}}
	for i := range dates {
		s.CompetitionID.Append(fmt.Sprint("C", i))
		s.CompetitionName.Append("Some")
	}
	for i := range persons {
		s.PersonID = append(s.PersonID, snapshot.PersonID([]byte(fmt.Sprintf("2020TE%04d", i))))
		s.PersonName.Append(fmt.Sprint("P", i))
		s.PersonCountry = append(s.PersonCountry, uint16(i%2))
	}
	slices.SortStableFunc(results, func(a, b testResult) int {
		return cmp.Or(cmp.Compare(a.event, b.event), cmp.Compare(a.competition, b.competition))
	})
	var events []uint8
	for _, r := range results {
		events = append(events, uint8(r.event))
		s.ResultCompetition = append(s.ResultCompetition, uint32(r.competition))
		s.ResultPerson = append(s.ResultPerson, uint32(r.person))
		s.ResultCountry = append(s.ResultCountry, uint16(r.person%2))
		s.ResultSingle = append(s.ResultSingle, int32(r.single))
		s.ResultAverage = append(s.ResultAverage, int32(r.average))
		s.ResultFlags = append(s.ResultFlags, r.flags)
	}
	s.BuildRankings(events)
	return s
}

// checkCharts compares the tables of the charts whose titles are in want. An
// empty table means that the chart must not exist.
func checkCharts(t *testing.T, s *snapshot.Snapshot, want map[string]string) {
	t.Helper()
	sections, err := buildSections(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range sections {
		for _, c := range s.Charts {
			got[c.Title] = fmt.Sprint(c.Rows)
			if len(c.Head) != len(c.Rows[0]) {
				t.Errorf("%s: %d headings for %d cells", c.Title, len(c.Head), len(c.Rows[0]))
			}
		}
	}
	for title, rows := range want {
		if got[title] != rows {
			t.Errorf("%s:\n got %s\nwant %s", title, got[title], rows)
		}
	}
}

func TestSections(t *testing.T) {
	// P0 has two events in the first competition.
	s := sectionsSnapshot(3, []uint32{20200101, 20220101}, []testResult{
		{0, 0, 0, 599, 599, 0}, {0, 0, 1, 1200, 1200, 0}, {0, 1, 0, 600, 600, 0}, {1, 0, 0, 900, 900, 0}, {2, 0, 1, -1, -1, 0},
	})
	checkCharts(t, s, map[string]string{
		"Which events are the most popular?": "[[Cube 2] [Small 1]]",
		"Who has competed the most?":         "[[P0 2 Aland] [P1 1 Bland]]",
		"How many people start each year?":   "[[2020 2] [2021 0] [2022 0]]",
		"Who fills the world top 100?":       "",
		"Where is cubing growing fastest?":   "",
		"Which events are growing?":          "",
	})
	sections, err := buildSections(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	// An average of exactly 12 seconds is not under 12.
	level := fmt.Sprint(sections[len(sections)-1].Charts[0].Rows)
	if want := "[[Under 6 50.0% 1] [Under 8 50.0% 1] [Under 10 50.0% 1] [Under 12 50.0% 1] [Under 15 100.0% 2]"; !strings.HasPrefix(level, want) {
		t.Errorf("level: got %s, want %s", level, want)
	}
}

func TestTopCountries(t *testing.T) {
	var results []testResult
	for p := range 120 {
		average := 1000 + p
		if p%2 == 1 && p > 60 { // 30 of Bland are fast
			average = 5000
		}
		results = append(results, testResult{0, 0, p, 900, average, 0})
	}
	checkCharts(t, sectionsSnapshot(120, []uint32{20200101}, results), map[string]string{
		"Who fills the world top 100?": "[[Aland 60] [Bland 40]]",
	})
	checkCharts(t, sectionsSnapshot(120, []uint32{20200101}, results[:99]), map[string]string{
		"Who fills the world top 100?": "",
	})
}

func TestGrowingCountries(t *testing.T) {
	// Aland goes from 100 to 150 new people, and Bland from 100 to 100. Who
	// started on the day of the export one year ago belongs to the year before.
	dates := []uint32{20200615, 20210615, 20210616}
	var results []testResult
	add := func(competition, first, people int) {
		for i := range people {
			results = append(results, testResult{0, competition, first + 2*i, 900, 0, 0})
		}
	}
	add(0, 0, 7) // too early to count
	add(1, 14, 100)
	add(1, 15, 100)
	add(2, 14, 3) // not new any more
	add(2, 214, 150)
	add(2, 215, 100)
	checkCharts(t, sectionsSnapshot(520, dates, results), map[string]string{
		"Where is cubing growing fastest?": "[[Aland +50% 100 150]]",
	})
}

func TestEventCharts(t *testing.T) {
	checkCharts(t, sectionsSnapshot(4, []uint32{20190301, 20191001, 20220101}, []testResult{
		// Cube: two people in 2019, one of them twice, and three now.
		{0, 0, 0, 900, 0, 0}, {0, 1, 0, 900, 0, 0}, {0, 1, 1, -1, 0, 0},
		{0, 2, 0, 900, 0, 0}, {0, 2, 1, 900, 0, 0}, {0, 2, 2, 900, 0, 0}, {0, 2, 3, -2, 0, 0},
		// Small: fewer people than before, and half of the results failed.
		{1, 0, 0, -1, 0, 0}, {1, 0, 1, 900, 0, 0}, {1, 1, 2, -1, 0, 0}, {1, 2, 0, 900, 0, 0},
		// Failed is no longer held.
		{2, 0, 0, -1, 0, 0},
	}), map[string]string{
		"Which events are growing?":      "[[Cube +100% 2 4]]",
		"Where do people fail the most?": "[[Small 50.0% 2 4] [Cube 16.7% 1 6]]",
	})
}
