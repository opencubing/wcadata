package web

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestFormatCount(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567"} {
		if got := formatCount(n); got != want {
			t.Errorf("formatCount(%d) = %q, want %q", n, got, want)
		}
	}
}

// made-up data: 150 persons of Aland with 3x3x3 singles, all equal from the
// 100th on, in 2020, and one of Cland with multi-blind in 2022.
func testSnapshot() *snapshot.Snapshot {
	s := &snapshot.Snapshot{CompetitionDate: []uint32{20201231, 20220105}}
	s.ExportDate = time.Date(2022, 3, 4, 5, 6, 7, 0, time.UTC)
	s.Events = []snapshot.Event{
		{ID: "333", Name: "3x3x3 Cube", Format: "time"},
		{ID: "333mbf", Name: "Multi", Format: "multi"},
		{ID: "unused", Name: "Unused", Format: "time"},
	}
	s.Continents = []snapshot.Continent{{Name: "Far East"}, {Name: "West"}}
	s.Countries = []snapshot.Country{{ISO2: "AA", Name: "Aland"}, {ISO2: "CC", Name: "Cland", Continent: 1}, {ISO2: "NN", Name: "Nobody"}}
	for i, name := range []string{"First", "Second"} {
		s.CompetitionID.Append(fmt.Sprintf("C%d", i+1))
		s.CompetitionName.Append(name)
	}
	var events []uint8
	add := func(name string, country, competition, single, average int, event uint8) {
		person := len(s.PersonID)
		s.PersonID = append(s.PersonID, snapshot.PersonID([]byte(fmt.Sprintf("2020TEST%02d", person%100))))
		s.PersonName.Append(name)
		s.PersonCountry = append(s.PersonCountry, uint16(country))
		s.ResultPerson = append(s.ResultPerson, uint32(person))
		s.ResultCountry = append(s.ResultCountry, uint16(country))
		s.ResultCompetition = append(s.ResultCompetition, uint32(competition))
		s.ResultSingle = append(s.ResultSingle, int32(single))
		s.ResultAverage = append(s.ResultAverage, int32(average))
		s.ResultFlags = append(s.ResultFlags, 0)
		events = append(events, event)
	}
	add("<b>Ann</b>", 0, 0, 900, 1000, 0)
	for i := 1; i < 150; i++ {
		add(fmt.Sprintf("Person %d", i), 0, 0, 1000+min(i, 99), 0, 0)
	}
	add("Cat", 1, 1, 970360001, 0, 1)
	s.BuildRankings(events)
	return s
}

func TestPages(t *testing.T) {
	h, err := New(testSnapshot(), "v1")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		path    string
		status  int
		want    []string
		wantNot []string
	}{
		{"/", 200, []string{`rel="canonical" href="/"`, ">Speed<", ">Level<", ">Growth<", "151 people", "as of March 4, 2022", `content="v1"`}, []string{"<script>", "NaN", "Inf"}},
		{"/rankings/333/single", 404, nil, nil},
		{"/missing", 404, []string{"Page not found", `href="/"`, "as of March 4, 2022"}, []string{"canonical"}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", tt.path, nil))
			body := w.Body.String()
			if w.Code != tt.status {
				t.Fatalf("status %d, want %d", w.Code, tt.status)
			}
			if !strings.Contains(w.Header().Get("Cache-Control"), "s-maxage=60") || (w.Header().Get("ETag") != "") != (tt.status == 200) {
				t.Errorf("headers %v", w.Header())
			}
			for _, want := range tt.want {
				if !strings.Contains(body, want) {
					t.Errorf("no %q in the page", want)
				}
			}
			for _, not := range tt.wantNot {
				if strings.Contains(body, not) {
					t.Errorf("%q is in the page", not)
				}
			}
		})
	}
}

// countriesSnapshot has a 3x3x3 single of one second more per person, from 10
// seconds in Aland and 12 in Bland, and too few people in Cland. Aland also has
// averages of one to two minutes. Nobody in Dland finished.
func countriesSnapshot() *snapshot.Snapshot {
	s := testSnapshot()
	s = &snapshot.Snapshot{CompetitionDate: s.CompetitionDate, CompetitionID: s.CompetitionID, CompetitionName: s.CompetitionName}
	s.ExportDate = time.Date(2022, 3, 4, 5, 6, 7, 0, time.UTC)
	s.Events = []snapshot.Event{{ID: "333", Name: "3x3x3 Cube", Format: "time"}, {ID: "333fm", Name: "Moves", Format: "number"}}
	s.Continents = []snapshot.Continent{{Name: "Asia"}, {Name: "North America"}}
	s.Countries = []snapshot.Country{{Name: "Aland"}, {Name: "Bland", Continent: 1}, {Name: "Cland"}, {Name: "Dland"}}
	var events []uint8
	for event := range 2 {
		for country, people := range []int{12, 10, 9, 10} {
			for i := range people {
				person := len(s.PersonID)
				s.PersonID = append(s.PersonID, snapshot.PersonID([]byte(fmt.Sprintf("2020TEST%02d", person%100))))
				s.PersonName.Append("Someone")
				s.PersonCountry = append(s.PersonCountry, uint16(country))
				single, average := 1000+200*country+100*i, 6000+3000*country+100*i
				if event == 1 {
					single, average = 20+i, 0
				}
				if country == 3 {
					single, average = -1, -1
				}
				s.ResultPerson = append(s.ResultPerson, uint32(person))
				s.ResultCountry = append(s.ResultCountry, uint16(country))
				s.ResultCompetition = append(s.ResultCompetition, 0)
				s.ResultSingle = append(s.ResultSingle, int32(single))
				s.ResultAverage = append(s.ResultAverage, int32(average))
				s.ResultFlags = append(s.ResultFlags, 0)
				events = append(events, uint8(event))
			}
		}
	}
	s.BuildRankings(events)
	return s
}

func TestFastestCountries(t *testing.T) {
	pages, err := buildFastest(countriesSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][][]string{
		"/countries/fastest/333/single":   {{"Aland", "14.50", "10.00", "19.00", "12"}, {"Bland", "16.50", "12.00", "21.00", "10"}},
		"/countries/fastest/333/average":  {{"Aland", "1:05", "1:00", "1:09", "12"}, {"Bland", "1:35", "1:30", "1:39", "10"}},
		"/countries/fastest/333fm/single": {{"Aland", "24.5", "20", "29", "12"}, {"Bland", "24.5", "20", "29", "10"}},
	}
	if len(pages) != len(want) {
		t.Errorf("%d pages, want %d", len(pages), len(want))
	}
	for _, p := range pages {
		if got := fmt.Sprint(p.Chart.Rows); got != fmt.Sprint(want[p.Path]) {
			t.Errorf("%s:\n got %v\nwant %v", p.Path, got, want[p.Path])
		}
		if len(p.Events) != 2 {
			t.Errorf("%s links to %d events, want 2", p.Path, len(p.Events))
		}
	}
	// Moves have no averages, so the link from the average leads to the single.
	if got := pages[1].Events[1].Path; got != "/countries/fastest/333fm/single" {
		t.Errorf("link to %s", got)
	}
}

// Every link of the site must lead to a page.
func TestLinks(t *testing.T) {
	h, err := New(countriesSnapshot(), "v1")
	if err != nil {
		t.Fatal(err)
	}
	links := regexp.MustCompile(`(?:href|action)="(/[^"]*)"`)
	seen, queue := map[string]bool{"/": true}, []string{"/"}
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Errorf("%s: status %d", path, w.Code)
		}
		for _, m := range links.FindAllStringSubmatch(w.Body.String(), -1) {
			if to := strings.ReplaceAll(m[1], "&amp;", "&"); !seen[to] {
				seen[to] = true
				queue = append(queue, to)
			}
		}
	}
}

func TestCountriesPage(t *testing.T) {
	h, err := New(countriesSnapshot(), "v1")
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string][]string{
		"/":                             {`href="/countries/fastest/333/average">Countries`, `href="/events">Events`, `href="/people">People`, `href="/trends">Trends`, `class="level" href="/level"`, `<li><a href="/countries/fastest/333/average">`, `<li><a href="/level">`},
		"/countries/fastest/333/single": {"Median of the 10 best 3x3x3 Cube singles", "in seconds", `class="column north-america"`, "Fastest countries in 3x3x3 Cube, by single"},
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
	h.ServeHTTP(w, httptest.NewRequest("GET", "/countries/fastest/333fm/average", nil))
	if w.Code != 404 {
		t.Errorf("a page without data has status %d", w.Code)
	}
}

func TestSections(t *testing.T) {
	// Two competitions for Ann, who has two events in the first one.
	s := &snapshot.Snapshot{CompetitionDate: []uint32{20200101, 20210101}}
	s.ExportDate = time.Date(2021, 3, 4, 0, 0, 0, 0, time.UTC)
	s.Events = []snapshot.Event{{ID: "333", Name: "Cube", Format: "time"}, {ID: "222", Name: "Small", Format: "time"}, {ID: "444", Name: "Failed", Format: "time"}}
	s.Continents = []snapshot.Continent{{Name: "Asia"}}
	s.Countries = []snapshot.Country{{Name: "Aland"}}
	for i, name := range []string{"Ann", "Bob", "Cat"} {
		s.PersonID = append(s.PersonID, snapshot.PersonID([]byte(fmt.Sprintf("2020TEST%02d", i))))
		s.PersonName.Append(name)
		s.PersonCountry = append(s.PersonCountry, 0)
	}
	var events []uint8
	for _, r := range [][4]int{{0, 0, 0, 599}, {0, 0, 1, 1200}, {0, 1, 0, 600}, {1, 0, 0, 900}, {2, 0, 1, -1}} { // event, competition, person, average
		events = append(events, uint8(r[0]))
		s.ResultCompetition = append(s.ResultCompetition, uint32(r[1]))
		s.ResultPerson = append(s.ResultPerson, uint32(r[2]))
		s.ResultCountry = append(s.ResultCountry, 0)
		s.ResultSingle = append(s.ResultSingle, int32(r[3]))
		s.ResultAverage = append(s.ResultAverage, int32(r[3]))
		s.ResultFlags = append(s.ResultFlags, 0)
	}
	s.BuildRankings(events)
	sections, err := buildSections(s)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"/events": "[[Cube 2] [Small 1]]",
		"/people": "[[Ann 2 Aland] [Bob 1 Aland]]",
		"/trends": "[[2020 2] [2021 0]]",
		// An average of exactly 12 seconds is not under 12.
		"/level": "[[Under 6 50.0% 1] [Under 8 50.0% 1] [Under 10 50.0% 1] [Under 12 50.0% 1] [Under 15 100.0% 2]",
	}
	if len(sections) != len(want) {
		t.Errorf("%d sections, want %d", len(sections), len(want))
	}
	for _, s := range sections {
		if got := fmt.Sprint(s.Chart.Rows); !strings.HasPrefix(got, want[s.Path]) {
			t.Errorf("%s: got %s, want %s", s.Path, got, want[s.Path])
		}
	}
}

func TestNotModified(t *testing.T) {
	h, err := New(testSnapshot(), "v1")
	if err != nil {
		t.Fatal(err)
	}
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest("GET", "/", nil))
	for header, want := range map[string]int{
		first.Header().Get("ETag"):        304,
		"W/" + first.Header().Get("ETag"): 304, // CloudFront weakens it when it compresses
		`"v0-1"`:                          200,
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("If-None-Match", header)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("If-None-Match %s: status %d, want %d", header, w.Code, want)
		}
	}
}

func TestHealth(t *testing.T) {
	h, err := New(testSnapshot(), "v1")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Body.String() != "v1" || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("got %q, headers %v", w.Body, w.Header())
	}
}

func BenchmarkFrontPage(b *testing.B) {
	h, err := New(testSnapshot(), "v1")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	r := httptest.NewRequest("GET", "/", nil)
	for b.Loop() {
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
}
