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
		{"/", 200, []string{`rel="canonical" href="/"`, ">Speed<", ">Level<", ">Growth<", "Competitors", "as of March 4, 2022", `content="v1"`}, []string{"<script>", "NaN", "Inf"}},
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

// Every link of the site must lead to a page.
func TestLinks(t *testing.T) {
	h, err := New(testSnapshot(), "v1")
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
