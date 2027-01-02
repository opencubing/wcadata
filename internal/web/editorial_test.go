package web

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestCompetitionTrends(t *testing.T) {
	s := sectionsSnapshot(3, []uint32{20190101, 20190701, 20200101, 20210101, 20210201, 20220101}, []testResult{
		{0, 0, 0, 1000, 0, 0}, {0, 0, 1, -1, -1, 0}, {1, 0, 0, 500, 0, 0}, {0, 1, 0, 900, 0, 0},
		{0, 2, 2, 900, 0, 0}, {0, 3, 1, 1100, 0, 0}, {0, 5, 2, 800, 0, 0},
	})
	checkCharts(t, s, map[string]string{
		"How many people compete each year?":         "[[2019 2 0 2] [2020 1 0 1] [2021 0 1 1] [2022 0 1 1]]",
		"How many competitions are there each year?": "[[2019 2] [2020 1] [2021 1] [2022 1]]",
		"How big is a competition?":                  "[[2019 1.5 2] [2020 1 1] [2021 1 1] [2022 1 1]]",
		"How many countries compete each year?":      "[[2019 2] [2020 1] [2021 1] [2022 1]]",
	})
	_, sizes := competitionAttendance(s)
	_, _, months, _ := competitionTrends(s, sizes)
	if got := fmt.Sprint(months.Rows[0], months.Rows[1], months.Rows[6]); got != "[January 1.0 3] [February 0.0 0] [July 0.3 1]" {
		t.Errorf("monthly results: %s", got)
	}
	checkCharts(t, sectionsSnapshot(1, []uint32{20220101}, nil), map[string]string{
		"How many people compete each year?":         "",
		"How many competitions are there each year?": "",
		"How big is a competition?":                  "",
		"When do people compete?":                    "",
		"How many countries compete each year?":      "",
	})
}

func TestRecordHistoryUsesCompetitionDates(t *testing.T) {
	s := sectionsSnapshot(2, []uint32{20190101, 20190701, 20200101, 20220101}, []testResult{
		{0, 0, 0, 1200, 1450, 0}, {0, 1, 0, 1000, 1150, 0}, {0, 1, 1, 900, 1200, 0},
		{0, 2, 0, -1, -1, 0}, {0, 3, 1, 850, 0, 0},
	})
	c := recordHistory(s, 0)
	if c == nil {
		t.Fatal("no record chart")
	}
	if got := fmt.Sprint(c.Rows); got != "[[2019 9.00 11.50] [2020 9.00 11.50] [2021 9.00 11.50] [2022 8.50 11.50]]" {
		t.Errorf("year-end records: %s", got)
	}
	if path := c.Lines[0].Path; strings.Count(path, "V") != 2 ||
		!strings.Contains(path, fmt.Sprintf("H%gV", recordX(c, 2019, 4, 20190701))) {
		t.Errorf("expected one change on July 1 and one change in 2022: %s", path)
	}
	if one := sectionsSnapshot(1, []uint32{20220101}, []testResult{{0, 0, 0, 800, 0, 0}}); recordHistory(one, 0) != nil {
		t.Error("a record chart needs more than one date")
	}
	s.Events[0].Format = "multi"
	if recordHistory(s, 0) != nil {
		t.Error("multi-blind has no record chart")
	}
}

func TestEventComparisons(t *testing.T) {
	var results []testResult
	for p := range 100 {
		results = append(results, testResult{0, 0, p, 800, 1000, 0}, testResult{0, 1, p, 1000, 1250, 0})
	}
	s := sectionsSnapshot(100, []uint32{20110101, 20210101}, results)
	faster, distance, gap, err := compareEvents(s)
	if err != nil || faster == nil || distance == nil || gap == nil {
		t.Fatalf("missing comparisons: %v", err)
	}
	for c, want := range map[*chart.Chart]string{faster: "[[Cube -25.0% 10.00 12.50 average]]", distance: "[[Cube 1.0 times 10.00 10.00 average]]", gap: "[[Cube 20.0% 100]]"} {
		if got := fmt.Sprint(c.Rows); got != want {
			t.Errorf("%s: got %s, want %s", c.Title, got, want)
		}
	}
	s = sectionsSnapshot(1, []uint32{20210101}, []testResult{{0, 0, 0, 900, 0, 0}})
	faster, distance, gap, err = compareEvents(s)
	if err != nil || faster != nil || distance != nil || gap != nil {
		t.Errorf("one time is not enough for the comparison charts: %v", err)
	}
}

func TestEventOverlapIsDirectional(t *testing.T) {
	s := sectionsSnapshot(3, []uint32{20220101}, []testResult{
		{0, 0, 0, 800, 0, 0}, {0, 0, 1, 900, 0, 0}, {0, 0, 2, 900, 0, 0},
		{1, 0, 0, 500, 0, 0}, {1, 0, 1, 600, 0, 0}, {2, 0, 0, 1200, 0, 0}, {2, 0, 1, -1, -1, 0},
	})
	c, err := eventTogether(s, eventUses(s))
	if err != nil || c == nil {
		t.Fatalf("no overlap chart: %v", err)
	}
	if c.Head[1] != "Small" || len(c.Head) != 4 {
		t.Errorf("3x3x3 should not have a column: %v", c.Head)
	}
	if got := fmt.Sprint(c.Rows); got != "[[Cube 66.7% (2) 33.3% (1) 3] [Small 100.0% (2) 50.0% (1) 2] [Failed 100.0% (1) 100.0% (1) 1]]" {
		t.Errorf("overlap: %s", got)
	}
	if c, err := eventTogether(s, []eventUse{{recent: 1}, {}, {}}); err != nil || c != nil {
		t.Errorf("one active event is not enough: %v", err)
	}
}

func TestTopHistoryUsesRepresentedCountry(t *testing.T) {
	var results []testResult
	for p := range 100 {
		results = append(results, testResult{0, 0, p, 800, 1000, 0}, testResult{0, 1, p, 850, 1100, 0})
	}
	s := sectionsSnapshot(100, []uint32{20200101, 20220101}, results)
	for i, c := range s.ResultCompetition {
		s.ResultCountry[i] = uint16(c)
	}
	c, err := topHistory(s, 0)
	if err != nil || c == nil {
		t.Fatalf("no top 100 chart: %v", err)
	}
	if got := fmt.Sprint(c.Rows); got != "[[2020 100.0% 0.0% 100] [2021 none none none] [2022 0.0% 100.0% 100]]" {
		t.Errorf("top 100: %s", got)
	}
	s = sectionsSnapshot(100, []uint32{20200101}, results[:1])
	if c, err := topHistory(s, 0); err != nil || c != nil {
		t.Errorf("one qualifying year is not enough: %v", err)
	}
}

func TestCountrySharesAndStaying(t *testing.T) {
	var results []testResult
	for p := range 200 {
		results = append(results, testResult{0, 0, p, 1000, 0, 0})
		if p%4 == 0 {
			results = append(results, testResult{1, 1, p, 500, 0, 0})
		}
	}
	s := sectionsSnapshot(201, []uint32{20100101, 20110101}, results)
	s.ExportDate = time.Date(2019, 1, 2, 0, 0, 0, 0, time.UTC)
	c := stayingCountries(s)
	if c == nil || fmt.Sprint(c.Rows) != "[[Aland 50.0% 50 100] [Bland 0.0% 0 100]]" {
		t.Fatalf("unexpected retention chart: %v", c)
	}
	charts, err := countryEventShares(s, []eventUse{{recent: 1}, {recent: 1}, {}}, []int{100, 100}, 200)
	if err != nil || charts[0] == nil || charts[1] == nil {
		t.Fatalf("no country events charts: %v", err)
	}
	if got := fmt.Sprint(charts[0].Rows, charts[1].Rows); got != "[[Cube 100.0% 100 100.0%] [Small 50.0% 50 25.0%]] [[Cube 100.0% 100 100.0%] [Small 0.0% 0 25.0%]]" {
		t.Errorf("country event shares: %s", got)
	}
	empty := sectionsSnapshot(1, []uint32{20200101}, nil)
	if c := stayingCountries(empty); c != nil {
		t.Error("retention needs at least 100 people")
	}
	charts, err = countryEventShares(empty, eventUses(empty), []int{0, 0}, 0)
	if err != nil || charts[0] != nil || charts[1] != nil {
		t.Errorf("countries without competitors must not have an event chart: %v", err)
	}
}

func TestLevelUsesSingleWhenNeeded(t *testing.T) {
	s := sectionsSnapshot(3, []uint32{20220101}, []testResult{
		{1, 0, 0, 900, 0, 0}, {1, 0, 1, 1000, 0, 0}, {1, 0, 2, 1200, 0, 0},
	})
	c, err := eventLevel(s, 1)
	if err != nil || c == nil {
		t.Fatalf("no level chart: %v", err)
	}
	if got := fmt.Sprint(c.Rows); got != "[[At most 9.00 33.3% 1] [At most 10.00 66.7% 2]]" || !strings.Contains(c.Note, "valid single") {
		t.Errorf("single comparison: %s; %s", got, c.Note)
	}
	if c, err := eventLevel(s, 2); err != nil || c != nil {
		t.Errorf("no valid results should mean no level chart: %v", err)
	}
}

func TestHostedCompetitionsUseVenue(t *testing.T) {
	s := sectionsSnapshot(2, []uint32{20190101, 20200101, 20210101, 20220101}, []testResult{
		{0, 0, 0, 900, 0, 0}, {0, 0, 1, 800, 0, 0}, {1, 0, 0, 500, 0, 0}, {0, 3, 1, -1, 0, 0},
	})
	s.CompetitionCountry = []uint16{1, 0, 1, 1}
	_, sizes := competitionAttendance(s)
	counts := competitionsByCountry(s, 2019, 4, sizes)
	if c := hostedCompetitions(s, 2019, counts[0], "asia"); c != nil {
		t.Fatal("a competition without results must not appear")
	}
	c := hostedCompetitions(s, 2019, counts[1], "north-america")
	if c == nil {
		t.Fatal("venue has no competition chart")
	}
	if got := fmt.Sprint(c.Rows); got != "[[2019 1] [2020 0] [2021 0] [2022 1]]" {
		t.Errorf("competitions in the host country: %s", got)
	}
	if !c.Columns[3].Faint {
		t.Error("unfinished year is not marked")
	}
}

func TestGenderTrendUsesWorldTotalsAndLeavesGaps(t *testing.T) {
	s := sectionsSnapshot(1, []uint32{20190101, 20220101}, []testResult{{0, 0, 0, 900, 0, 0}, {0, 1, 0, 800, 0, 0}})
	s.GenderByYear = []snapshot.GenderYear{{Women: 15, Known: 100}, {Women: 4, Known: 90}, {Women: 24, Known: 200}, {}}
	c := genderTrend(s)
	if c == nil {
		t.Fatal("no gender chart")
	}
	if got := fmt.Sprint(c.Rows); got != "[[2019 15.0% 15 100] [2020 none none none] [2021 12.0% 24 200] [2022 none none none]]" {
		t.Errorf("worldwide shares: %s", got)
	}
	if strings.Count(c.Lines[0].Path, "M") != 2 {
		t.Errorf("the line crosses a year with insufficient data: %s", c.Lines[0].Path)
	}
	s.GenderByYear[2] = snapshot.GenderYear{}
	if c := genderTrend(s); c != nil {
		t.Error("one qualifying year must not show a trend")
	}
}
