package analysis

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

// testResult is a snapshottest.Result that the tables of this package can write without the names of its fields.
type testResult struct {
	Event, Competition, Person, Single, Average int
	Flags                                       snapshot.Flags
}

func buildSnapshot(persons int, dates []uint32, results []testResult) *snapshot.Snapshot {
	all := make([]snapshottest.Result, len(results))
	for i, r := range results {
		all[i] = snapshottest.Result(r)
	}
	return snapshottest.Build(persons, dates, all)
}

// The number of persons must be even to keep their countries.
func crowd(copies, persons int, results []testResult) []testResult {
	var all []testResult
	for i := range copies {
		for _, r := range results {
			r.Person += i * persons
			all = append(all, r)
		}
	}
	return all
}

// An empty table means that the chart must not exist.
func checkCharts(t *testing.T, s *snapshot.Snapshot, want map[string]string) {
	t.Helper()
	visits, sizes := competitionAttendance(s)
	sections, err := BuildSections(s, nil, EventUses(s), visits, sizes)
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
	s := buildSnapshot(3, []uint32{20200101, 20220101}, []testResult{
		{0, 0, 0, 599, 599, 0}, {0, 0, 1, 1200, 1200, 0}, {0, 1, 0, 600, 600, 0}, {1, 0, 0, 900, 900, 0}, {2, 0, 1, -1, -1, 0},
	})
	checkCharts(t, s, map[string]string{
		"Which events are the most popular?":                 "[[Cube 2] [Small 1]]",
		"Who has competed the most?":                         "[[P0 2 Aland] [P1 1 Bland]]",
		"How many people compete each year?":                 "[[2020 2 0 2] [2021 0 0 0] [2022 0 1 1]]",
		"Who has broken the most world records?":             "",
		"Who fills the world top 100?":                       "",
		"Where is cubing growing fastest?":                   "",
		"Which events are growing?":                          "",
		"Who keeps competing?":                               "[[1 year later 50.0% 1 2] [2 years later 50.0% 1 2]]",
		"How do results change with competition experience?": "",
		"Is the final slower than the first round?":          "",
	})
	visits, sizes := competitionAttendance(s)
	sections, err := BuildSections(s, nil, EventUses(s), visits, sizes)
	if err != nil {
		t.Fatal(err)
	}
	level := fmt.Sprint(sections[len(sections)-1].Charts[0].Rows)
	if want := "[[Under 6 50.0% 1] [Under 8 50.0% 1] [Under 10 50.0% 1] [Under 12 50.0% 1] [Under 15 100.0% 2]"; !strings.HasPrefix(level, want) {
		t.Errorf("level: got %s, want %s", level, want)
	}
}

func TestPeopleCareerCharts(t *testing.T) {
	s := buildSnapshot(3, []uint32{20200101, 20210101, 20220101}, []testResult{
		{0, 0, 0, 900, 0, 0}, {0, 0, 0, 850, 0, 0}, {0, 1, 0, 810, 0, 0}, {1, 0, 0, 500, 0, 0},
		{0, 0, 1, -1, -1, 0}, {1, 1, 1, -2, -2, 0}, {2, 2, 1, 0, 0, 0},
		{0, 0, 2, 950, 0, 0}, {1, 0, 2, -1, -1, 0},
	})
	checkCharts(t, s, map[string]string{
		"How many competitions do people go to?": "[[1 1] [2 1] [3-5 1] [6-10 0] [11-25 0] [26-50 0] [51+ 0]]",
		"How many events do people try?":         "[[1 1] [2 1] [3 0] [4 0] [5 0] [6-10 0] [11+ 0]]",
	})
}

func TestPeopleCareerChartsInsufficient(t *testing.T) {
	checkCharts(t, buildSnapshot(1, nil, nil), map[string]string{
		"How many competitions do people go to?": "",
		"How many events do people try?":         "",
	})
	s := buildSnapshot(1, []uint32{20200101}, []testResult{{0, 0, 0, -1, -1, 0}})
	checkCharts(t, s, map[string]string{
		"How many competitions do people go to?": "[[1 1] [2 0] [3-5 0] [6-10 0] [11-25 0] [26-50 0] [51+ 0]]",
		"How many events do people try?":         "",
	})
}

func TestTopCountries(t *testing.T) {
	var results []testResult
	for p := range 120 {
		average := 1000 + p
		if p%2 == 1 && p > 60 {
			average = 5000
		}
		results = append(results, testResult{0, 0, p, 900, average, 0})
	}
	checkCharts(t, buildSnapshot(120, []uint32{20200101}, results), map[string]string{
		"Who fills the world top 100?": "[[Aland 60] [Bland 40]]",
	})
	checkCharts(t, buildSnapshot(120, []uint32{20200101}, results[:99]), map[string]string{
		"Who fills the world top 100?": "",
	})
}

func TestGrowingCountries(t *testing.T) {
	// Who started on the day of the export one year ago belongs to the year before.
	dates := []uint32{20200615, 20210615, 20210616}
	var results []testResult
	add := func(competition, first, people int) {
		for i := range people {
			results = append(results, testResult{0, competition, first + 2*i, 900, 0, 0})
		}
	}
	add(0, 0, 7)
	add(1, 14, 100)
	add(1, 15, 100)
	add(2, 14, 3)
	add(2, 214, 150)
	add(2, 215, 100)
	checkCharts(t, buildSnapshot(520, dates, results), map[string]string{
		"Where is cubing growing fastest?": "[[Aland +50% 100 150]]",
	})
}

func TestEventCharts(t *testing.T) {
	checkCharts(t, buildSnapshot(4, []uint32{20190301, 20191001, 20220101}, []testResult{
		{0, 0, 0, 900, 0, 0}, {0, 1, 0, 900, 0, 0}, {0, 1, 1, -1, 0, 0},
		{0, 2, 0, 900, 0, 0}, {0, 2, 1, 900, 0, 0}, {0, 2, 2, 900, 0, 0}, {0, 2, 3, -2, 0, 0},
		{1, 0, 0, -1, 0, 0}, {1, 0, 1, 900, 0, 0}, {1, 1, 2, -1, 0, 0}, {1, 2, 0, 900, 0, 0},
		{2, 0, 0, -1, 0, 0},
	}), map[string]string{
		"Which events are growing?":                                 "[[Cube +100% 2 4]]",
		"Which events have the most rounds without a valid result?": "[[Small 50.0% 2 4] [Cube 16.7% 1 6]]",
	})
}

func TestPractice(t *testing.T) {
	var dates []uint32
	var results []testResult
	for c := range 31 {
		dates = append(dates, 20200101+uint32(c))
		if c > 0 {
			results = append(results, testResult{0, c, 0, 900, 4000 - 100*c, 0}, testResult{0, c, 0, 900, 3900 - 100*c, 0})
		} else {
			results = append(results, testResult{0, c, 0, -1, -1, 0})
		}
		results = append(results, testResult{0, c, 1, 900, 2000, 0})
		if c < 29 {
			results = append(results, testResult{0, c, 2, 900, 100, 0})
		}
	}
	checkCharts(t, buildSnapshot(200, dates, crowd(50, 4, results)), map[string]string{
		"How do results change with competition experience?": "[[1st 29.00] [2nd 28.50] [3rd 28.00] [5th 27.00] [10th 24.50] [15th 22.00] [20th 19.50] [30th 14.50]]",
	})
}

func TestWorldRecords(t *testing.T) {
	both := snapshot.SingleRecord | snapshot.AverageRecord
	checkCharts(t, buildSnapshot(3, []uint32{20200101}, []testResult{
		{0, 0, 0, 900, 900, snapshot.SingleRecord | snapshot.FinalRound}, {0, 0, 1, 800, 900, both}, {1, 0, 1, 800, 900, snapshot.AverageRecord}, {0, 0, 2, 900, 900, snapshot.FinalRound},
	}), map[string]string{
		"Who has broken the most world records?": "[[P1 3 Bland] [P0 1 Aland]]",
	})
}

func TestSlowerFinals(t *testing.T) {
	first, final := snapshot.FirstRound, snapshot.FinalRound
	checkCharts(t, buildSnapshot(200, []uint32{20200101, 20200201}, crowd(50, 4, []testResult{
		// The final may come first. An equal average is not slower.
		{0, 0, 0, 600, 701, final}, {0, 0, 0, 600, 699, first},
		{0, 0, 1, 600, 650, first}, {0, 0, 1, 600, 650, final},
		{0, 0, 2, 600, 700, first}, {0, 0, 2, 600, 900, 0}, {0, 0, 2, 600, 690, final},
		{0, 0, 3, 600, 2000, first}, {0, 0, 3, 600, -1, final},
		// The only round is a final, so the one of the other competition is not used.
		{0, 1, 0, 600, 900, final},
	})), map[string]string{
		"Is the final slower than the first round?": "[[Under 7 s 50.0% 50 100] [7 to 8 s 0.0% 0 50]]",
	})
}

func TestRetention(t *testing.T) {
	// The export is from June 15, 2022, so the start in 2020 only counts for the first two bars.
	checkCharts(t, buildSnapshot(6, []uint32{20091231, 20100501, 20110501, 20141231, 20150101, 20200101, 20211231}, []testResult{
		{0, 0, 0, 900, 0, 0}, {0, 6, 0, 900, 0, 0},
		{0, 1, 1, 900, 0, 0}, {0, 2, 1, 900, 0, 0},
		{0, 2, 2, 900, 0, 0},
		{0, 3, 3, 900, 0, 0}, {0, 6, 3, 900, 0, 0},
		{0, 4, 4, 900, 0, 0}, {0, 6, 4, 900, 0, 0},
		{0, 5, 5, 900, 0, 0}, {0, 6, 5, 900, 0, 0},
	}), map[string]string{
		"Who keeps competing?": "[[1 year later 83.3% 5 6] [2 years later 50.0% 3 6] [3 years later 60.0% 3 5] [4 years later 60.0% 3 5] [5 years later 60.0% 3 5] [7 years later 40.0% 2 5]]",
	})
}
