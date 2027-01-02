package analysis

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestEventPages(t *testing.T) {
	s := snapshottest.Pages()
	pages, err := BuildEventPages(s, EventUses(s), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"/events/333": {
			"Speed [[2022 10.00 10.90 12.00]]",
			"Level [[11 to 12 seconds 10] [12 to 13 seconds 10] [13 to 14 seconds 10] [14 to 15 seconds 10]]",
			"Growth [[2022 40]]",
		},
		"/events/333fm": {
			"Results [[2022 25 25 27]]",
			"Level [[25 moves 10] [26 moves 10] [27 moves 10] [28 moves 10]]",
			"Growth [[2022 40]]",
		},
		"/events/333mbf": {
			"Results [[2022 10 10 8]]",
			"Level [[7 points 10] [8 points 10] [9 points 10] [10 points 10]]",
			"Growth [[2022 40]]",
		},
	}
	if len(pages) != len(want) {
		t.Errorf("%d pages, want %d", len(pages), len(want))
	}
	for _, p := range pages {
		var got []string
		for _, c := range p.Cards {
			got = append(got, fmt.Sprint(c.Title, " ", c.Rows))
		}
		if fmt.Sprint(got) != fmt.Sprint(want[p.Path]) {
			t.Errorf("%s:\n got %s\nwant %s", p.Path, got, want[p.Path])
		}
	}
}

func TestLevelChartOpenEnd(t *testing.T) {
	var results []testResult
	for p := range 100 {
		average := 6000 + 600*p
		if p >= 95 {
			average = 200_000
		}
		results = append(results, testResult{0, 0, p, average, average, 0})
	}
	c, err := levelChart(buildSnapshot(100, []uint32{20200101}, results), 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := "[[1:00 to 2:00 10] [2:00 to 3:00 10] [3:00 to 4:00 10] [4:00 to 5:00 10] [5:00 to 6:00 10] [6:00 to 7:00 10] [7:00 to 8:00 10] [8:00 to 9:00 10] [9:00 to 10:00 10] [10:00 to 11:00 5] [11:00 to 12:00 0] [12:00 to 13:00 0] [13:00 or more 5]]"; fmt.Sprint(c.Rows) != want {
		t.Errorf(" got %s\nwant %s", c.Rows, want)
	}
	if !strings.Contains(c.Note, "groups of 60 seconds") {
		t.Errorf("note %q", c.Note)
	}
}

func TestCountryPages(t *testing.T) {
	s := snapshottest.Pages()
	visits, sizes := competitionAttendance(s)
	pages, err := BuildCountryPages(s, EventUses(s), visits, sizes)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 || pages[0].Path != "/countries/aland" || pages[1].Path != "/countries/bland" {
		t.Fatalf("%d pages", len(pages))
	}
	p := pages[0]
	if want := "20 people have competed, 50.0% of the world. It is number 1 of all countries by people."; p.Intro != want {
		t.Errorf("intro %q", p.Intro)
	}
	checkPage(t, p, map[string]string{
		"Speed":                            "[[2022 10.00 11.80 12.00]]",
		"Level":                            "[[11 to 12 seconds 5] [12 to 13 seconds 5] [13 to 14 seconds 5] [14 to 15 seconds 5]]",
		"Growth":                           "[[2020 20] [2021 0] [2022 20]]",
		"How many people start each year?": "[[2020 20] [2021 0] [2022 0]]",
		"Who keeps competing?":             "",
	})
	if got := fmt.Sprint(p.Charts[0].Rows); !strings.Contains(got, "[3x3x3 Cube 10.0% 2 20]") {
		t.Errorf("best events %s", got)
	}
	if got := fmt.Sprint(p.Charts[len(p.Charts)-1].Rows); !strings.HasPrefix(got, "[[P0 2] [P2 2]") {
		t.Errorf("most competitions %s", got)
	}
}

// An empty table means that the chart must not exist.
func checkPage(t *testing.T, p *CountryPage, want map[string]string) {
	t.Helper()
	got := map[string]string{}
	for _, c := range slices.Concat(p.Cards, p.Charts) {
		got[c.Title] = fmt.Sprint(c.Rows)
		if len(c.Head) != len(c.Rows[0]) {
			t.Errorf("%s, %s: %d headings for %d cells", p.Heading, c.Title, len(c.Head), len(c.Rows[0]))
		}
	}
	for title, rows := range want {
		if got[title] != rows {
			t.Errorf("%s, %s:\n got %s\nwant %s", p.Heading, title, got[title], rows)
		}
	}
}

func TestCountryPeopleOverTime(t *testing.T) {
	var results []testResult
	for p := range 200 {
		if p%2 == 0 {
			results = append(results, testResult{0, 0, p, 900, 0, 0}, testResult{0, 2, p, 900, 0, 0})
		} else {
			results = append(results, testResult{0, 1, p, 900, 0, 0})
		}
	}
	dates := []uint32{20100501, 20120101, 20220101}
	build := func(results []testResult) []*CountryPage {
		s := buildSnapshot(200, dates, slices.Clone(results))
		visits, sizes := competitionAttendance(s)
		pages, err := BuildCountryPages(s, EventUses(s), visits, sizes)
		if err != nil || len(pages) != 2 {
			t.Fatalf("%d pages, %v", len(pages), err)
		}
		return pages
	}
	pages := build(results)
	checkPage(t, pages[0], map[string]string{
		"Level": "",
		"Who keeps competing?": "[[1 year later 100.0% 100 100 50.0%] [2 years later 100.0% 100 100 50.0%] [3 years later 100.0% 100 100 50.0%] " +
			"[4 years later 100.0% 100 100 50.0%] [5 years later 100.0% 100 100 50.0%] [7 years later 100.0% 100 100 50.0%]]",
	})
	years := " [2013 0] [2014 0] [2015 0] [2016 0] [2017 0] [2018 0] [2019 0] [2020 0] [2021 0] [2022 0]]"
	checkPage(t, pages[1], map[string]string{
		"Growth":                           "[[2012 100]" + years,
		"How many people start each year?": "[[2012 100]" + years,
	})
	checkPage(t, build(results[:len(results)-1])[1], map[string]string{"Who keeps competing?": ""})
}

func TestCountryID(t *testing.T) {
	for name, want := range map[string]string{
		"Spain": "spain", "United States": "united-states", "Türkiye": "turkiye", "Côte d'Ivoire": "cote-divoire",
		"Guinea-Bissau": "guinea-bissau", "Republic (North)": "republic-north", "中国": "",
	} {
		if got := countryID(name); got != want {
			t.Errorf("countryID(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSpeedChartStart(t *testing.T) {
	results := []testResult{{0, 0, 0, 900_000, 0, 0}}
	for p := range 10 {
		results = append(results, testResult{0, 1, p, 1000, 0, 0})
	}
	results = append(results, testResult{0, 2, 0, 800, 0, 0})
	c, err := speedChart(buildSnapshot(10, []uint32{20190101, 20200101, 20210101}, results), 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := "[[2020 10.00 10.00] [2021 none none]]"; fmt.Sprint(c.Rows) != want {
		t.Errorf("got %s, want %s", c.Rows, want)
	}
}
