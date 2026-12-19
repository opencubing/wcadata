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

func TestFormatValue(t *testing.T) {
	tests := []struct {
		format string
		kind   snapshot.Kind
		value  int
		want   string // and the detail, if any
	}{
		{"time", snapshot.Single, 5, "0.05"},
		{"time", snapshot.Single, 5999, "59.99"},
		{"time", snapshot.Average, 6000, "1:00.00"},
		{"time", snapshot.Single, 360001, "1:00:00.01"},
		{"number", snapshot.Single, 25, "25"},
		{"number", snapshot.Average, 2603, "26.03"},
		{"multi", snapshot.Single, 970360001, "3/4 1:00:00"},
		{"multi", snapshot.Single, 580354900, "41/41 59:09"},
		{"multi", snapshot.Single, 979999901, "3/4"},  // unknown time
		{"multi", snapshot.Single, 1970299999, "2/2"}, // old encoding, unknown time
		{"multi", snapshot.Single, 1950600754, "4/6 12:34"},
	}
	for _, tt := range tests {
		value, detail := formatValue(tt.format, tt.kind, tt.value)
		if got := strings.TrimSpace(value + " " + detail); got != tt.want {
			t.Errorf("formatValue(%s, %d, %d) = %q, want %q", tt.format, tt.kind, tt.value, got, tt.want)
		}
	}
}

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
		{"/", 200, []string{`rel="canonical" href="/rankings/333/single"`, "3x3x3 Cube single ranking: World, all time", "&lt;b&gt;Ann&lt;/b&gt;", ">9.00<", "1 to 100 of 150", "page=2", "as of March 4, 2022", `content="v1"`}, []string{"<b>Ann", "Unused", "Nobody<", `rel="prev"`, "2021"}},
		{"/rankings/333/single?page=2", 200, []string{"101 to 150 of 150", `href="/rankings/333/single" rel="prev"`, `<td class="rank">100</td>`}, []string{`rel="next"`, `<td class="rank">101</td>`}},
		{"/rankings/333/average", 200, []string{">10.00<", "1 to 1 of 1"}, nil},
		{"/rankings/333mbf/single?region=west&year=2022", 200, []string{"3/4<small>1:00:00</small>", "Cat", "Jan 5, 2022", `<option value="west" selected>`, "<option selected>2022", `href="/rankings/333/single?region=west&amp;year=2022"`}, []string{">Average<"}},
		{"/rankings/333/single?region=far-east", 200, []string{"of 150"}, nil},
		{"/rankings/333/single?region=aa&year=", 200, []string{"Aland, all time", `rel="canonical" href="/rankings/333/single?region=aa"`}, nil},
		{"/rankings/333/single?region=cc", 200, []string{"Nobody has a result here yet"}, []string{"<table"}},
		{"/rankings/333/single?utm_source=x", 200, []string{"of 150"}, []string{"utm_source"}},

		{"/rankings/999/single", 404, []string{"Page not found"}, nil},
		{"/rankings/unused/single", 404, nil, nil},
		{"/rankings/333/best", 404, nil, nil},
		{"/rankings/333mbf/average", 404, nil, nil},
		{"/rankings/333/single?region=AA", 404, nil, nil},
		{"/rankings/333/single?region=nn", 404, nil, nil},
		{"/rankings/333/single?region=aa&region=cc", 404, nil, nil},
		{"/rankings/333/single?year=2021", 404, nil, nil},
		{"/rankings/333/single?page=0", 404, nil, nil},
		{"/rankings/333/single?page=1", 404, nil, nil},
		{"/rankings/333/single?page=02", 404, nil, nil},
		{"/rankings/333/single?page=3", 404, nil, nil},
		{"/rankings/333/single?page=99999999999999999999", 404, nil, nil},
		{"/missing", 404, nil, nil},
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
	if len(seen) < 5 {
		t.Errorf("only found %v", seen)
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

func BenchmarkRankingPage(b *testing.B) {
	h, err := New(testSnapshot(), "v1")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	r := httptest.NewRequest("GET", "/rankings/333/single", nil)
	for b.Loop() {
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
}
