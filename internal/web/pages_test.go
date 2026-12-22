package web

import (
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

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

func TestCompetitionLeadersOnPeople(t *testing.T) {
	h, err := New(sectionsSnapshot(2, []uint32{20210101, 20220101}, []testResult{
		{0, 0, 0, 800, 900, snapshot.FirstRound},
		{0, 0, 0, 850, 950, snapshot.FinalRound},
		{1, 0, 0, 500, 550, 0},
		{0, 1, 0, 900, 950, 0},
		{0, 1, 1, 950, 1000, 0},
	}), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: status %d", path, w.Code)
		}
		return w.Body.String()
	}
	if !strings.Contains(get("/"), `href="/people#competitions"`) {
		t.Error("the homepage does not link to the competition leaders")
	}
	if !strings.Contains(get("/people"), `href="/chart-data/people/competitions.csv"`) || strings.Contains(get("/trends"), `id="competitions"`) {
		t.Error("the competition leaders must be on People only")
	}
	got := get("/chart-data/people/competitions.csv")
	if want := "Person,Competitions,Country\nP0,2,Aland\nP1,1,Bland\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if get("/chart-data/people/competitions.csv") != got {
		t.Error("Trends and People should show the same attendance totals")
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
	visits, sizes := competitionAttendance(s)
	pages, err := buildCountryPages(s, eventUses(s), visits, sizes)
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
func checkPage(t *testing.T, p *countryPage, want map[string]string) {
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
	build := func(results []testResult) []*countryPage {
		s := sectionsSnapshot(200, dates, slices.Clone(results))
		visits, sizes := competitionAttendance(s)
		pages, err := buildCountryPages(s, eventUses(s), visits, sizes)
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

func TestMenuAndTabs(t *testing.T) {
	h, err := New(pagesSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string][]string{
		"/": {"<div class=\"header-item\">\n<a href=\"/events\">Events</a>", `<a href="/events#popular">Participation by event</a>`, `<a href="/people#times">Competitions per person</a>`,
			`<a href="/about#methodology">`, `<a href="/" aria-current="page">All years</a>`, `<h2>Main events</h2>`, `<li><a href="/events/333">3x3x3</a></li>`, "Competitors</h2>", "Competitions</h2>"},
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

func TestBarLinks(t *testing.T) {
	h, err := New(pagesSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: status %d", path, w.Code)
		}
		return w.Body.String()
	}
	for path, want := range map[string][]string{
		"/events":          {`<a href="/events/333" aria-label="3x3x3 Cube: 40">`, `href="/icons-7.svg#333"`},
		"/people":          {`<a href="https://www.worldcubeassociation.org/persons/2020TE0000" aria-label="P0: 2">`, `href="/icons-7.svg#es"`, `<li class="north-america" data-group="north-america">North America</li>`},
		"/countries/aland": {`class="icon" aria-hidden="true"><use href="/icons-7.svg#es"/>`, `class="column faint"`, "2022 data are year to date."},
		"/icons-7.svg":     {`<symbol id="333"`, `<symbol id="333mbf"`, `<symbol id="es"`, `<symbol id="mx"`, `<symbol id="chart-people-times"`, `<symbol id="chart-people-events"`, `<symbol id="chart-trends-gender"`, `<symbol id="chart-country-held"`},
	} {
		body := get(path)
		for _, text := range want {
			if !strings.Contains(body, text) {
				t.Errorf("%s: no %q", path, text)
			}
		}
	}
	if body := get("/events"); strings.Contains(body, `href="/events/magic"`) {
		t.Error("an event that is not held has a link")
	}
}
