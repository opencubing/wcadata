package web

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// pagesSnapshot has 40 persons, half from Aland, with recent results in an event
// of each format. Magic is no longer held.
func pagesSnapshot() *snapshot.Snapshot {
	var results []testResult
	for p := range 40 {
		results = append(results,
			testResult{0, 1, p, 1000 + 10*p, 1100 + 10*p, 0},
			testResult{1, 1, p, 25 + p/10, 0, 0},
			// From 10 points down to 7, in ten minutes.
			testResult{2, 1, p, (89+p/10)*10_000_000 + 600*100, 0, 0},
			testResult{3, 0, p, 100, 0, 0})
	}
	s := sectionsSnapshot(40, []uint32{20200101, 20220101}, results)
	s.Events = []snapshot.Event{
		{ID: "333", Name: "3x3x3 Cube", Format: "time"}, {ID: "333fm", Name: "3x3x3 Fewest Moves", Format: "number"},
		{ID: "333mbf", Name: "3x3x3 Multi-Blind", Format: "multi"}, {ID: "magic", Name: "Magic", Format: "time"},
	}
	var events []uint8
	for e := range uint8(4) {
		for range 40 {
			events = append(events, e)
		}
	}
	s.BuildRankings(events)
	return s
}

func TestEventPages(t *testing.T) {
	s := pagesSnapshot()
	pages, err := buildEventPages(s, eventUses(s), nil)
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

// Most people are in the first columns, and the last one holds the others.
func TestLevelChartOpenEnd(t *testing.T) {
	var results []testResult
	for p := range 100 {
		average := 6000 + 600*p // from one to more than ten minutes
		if p >= 95 {
			average = 200_000
		}
		results = append(results, testResult{0, 0, p, average, average, 0})
	}
	c, err := levelChart(sectionsSnapshot(100, []uint32{20200101}, results), 0)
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
	s := pagesSnapshot()
	pages, err := buildCountryPages(s, eventUses(s), competitionCounts(s))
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
	// Persons 0 and 2 are among the best 4 of the 40.
	if got := fmt.Sprint(p.Charts[0].Rows); !strings.Contains(got, "[3x3x3 Cube 10.0% 2 20]") {
		t.Errorf("best events %s", got)
	}
	if got := fmt.Sprint(p.Charts[1].Rows); got != "[[2020 20] [2021 0] [2022 20]]" {
		t.Errorf("people by year %s", got)
	}
	if got := fmt.Sprint(p.Charts[2].Rows); !strings.HasPrefix(got, "[[P0 2] [P2 2]") {
		t.Errorf("most competitions %s", got)
	}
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

func TestMenuAndTabs(t *testing.T) {
	h, err := New(pagesSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string][]string{
		"/": {`<a href="/events/333mbf">3x3x3 Multi-Blind</a>`, `<a href="/events#blindfolded">Blindfolded</a>`, `<a href="/countries/aland">Aland</a>`,
			`<a href="/people#competitions">Most competitions</a>`, `<a href="/about#methodology">`, `<a href="/" aria-current="page">3x3x3</a>`, "More about 3x3x3", "Speed</h2>", "Level</h2>", "Growth</h2>"},
		"/events": {`id="blindfolded"`, `id="popular"`},
		"/about":  {"June 15, 2022", "Methodology"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		for _, text := range want {
			if w.Code != 200 || !strings.Contains(w.Body.String(), text) {
				t.Errorf("%s: status %d, no %q", path, w.Code, text)
			}
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/events/magic", nil))
	if w.Code != 404 {
		t.Errorf("an event that is not held has status %d", w.Code)
	}
}

// A slow result of the early years must not set the scale of the others.
func TestSpeedChartStart(t *testing.T) {
	results := []testResult{{0, 0, 0, 900_000, 0, 0}}
	for p := range 10 {
		results = append(results, testResult{0, 1, p, 1000, 0, 0})
	}
	results = append(results, testResult{0, 2, 0, 800, 0, 0})
	c, err := speedChart(sectionsSnapshot(10, []uint32{20190101, 20200101, 20210101}, results), 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := "[[2020 10.00 10.00] [2021 none none]]"; fmt.Sprint(c.Rows) != want {
		t.Errorf("got %s, want %s", c.Rows, want)
	}
}
