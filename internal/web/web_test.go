package web

import (
	"fmt"
	"image/png"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestFormatCount(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567"} {
		if got := locale.FormatCount(n); got != want {
			t.Errorf("formatCount(%d) = %q, want %q", n, got, want)
		}
	}
}

// 150 persons of Aland with 3x3x3 singles, all equal from the 100th on, and one of Cland with multi-blind.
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
	h, err := New(testSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		path    string
		status  int
		want    []string
		wantNot []string
	}{
		{"/", 200, []string{`rel="canonical" href="https://example.com/"`, "151 people", "as of March 4, 2022", `href="https://www.worldcubeassociation.org/">World Cube Association`, `content="v1"`, `href="/terms-of-use"`, `href="/data-sources"`, `href="/privacy-policy"`}, []string{"<script>", "NaN", "Inf", `href="https://worldcubeassociation.org/results"`}},
		{"/about", 200, []string{`id="methodology"`, `id="data"`, `href="/data-sources"`}, nil},
		{"/terms-of-use", 200, []string{`rel="canonical" href="https://example.com/terms-of-use"`, `<h1>Terms of use</h1>`, "not affiliated with or endorsed"}, nil},
		{"/data-sources", 200, []string{`rel="canonical" href="https://example.com/data-sources"`, `<h1>Data sources</h1>`, `href="https://worldcubeassociation.org/results">official competition results`, "as of March 4, 2022"}, nil},
		{"/privacy-policy", 200, []string{`rel="canonical" href="https://example.com/privacy-policy"`, `<h1>Privacy policy</h1>`, "Cloudflare may set security cookies", "Corrections and privacy requests"}, nil},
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
			if w.Header().Get("Referrer-Policy") != "no-referrer" || w.Header().Get("X-Content-Type-Options") != "nosniff" ||
				w.Header().Get("Strict-Transport-Security") != "max-age=31536000" ||
				!strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") ||
				!strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self' https://static.cloudflareinsights.com;") {
				t.Errorf("missing page protections: %v", w.Header())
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

func TestPrivacyContact(t *testing.T) {
	data := testSnapshot()
	h, err := NewWithOperator(data, "v1", "https://example.com", Operator{Name: "Example Operator", PrivacyEmail: "privacy@example.com", Country: "Canada"})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/privacy-policy", nil))
	if body := w.Body.String(); !strings.Contains(body, "Example Operator operates WCA Analysis from Canada.") ||
		!strings.Contains(body, `href="mailto:privacy@example.com"`) {
		t.Fatal("privacy notice is missing the configured operator or contact")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if body := w.Body.String(); !strings.Contains(body, `href="https://github.com/bryanlundberg">Bryan Lundberg`) ||
		!strings.Contains(body, `rel="icon" href="/brand-3.svg"`) {
		t.Fatal("the page is missing the maintainer credit or red favicon")
	}
	for _, operator := range []Operator{{Name: "Incomplete"}, {Name: "Invalid", PrivacyEmail: "privacy@example.com?bcc=other@example.com"}} {
		if _, err := NewWithOperator(data, "v1", "https://example.com", operator); err == nil {
			t.Errorf("accepted an incomplete or invalid privacy contact")
		}
	}
}

// One second more per person, from 10 seconds in Aland and 12 in Bland. Too few people in Cland, and nobody finished in Dland.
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

func TestLinks(t *testing.T) {
	for name, data := range map[string]*snapshot.Snapshot{"countries": countriesSnapshot(), "events": pagesSnapshot()} {
		h, err := New(data, "v1", "https://example.com")
		if err != nil {
			t.Fatal(err)
		}
		links := regexp.MustCompile(`(?:href|action)="([/#][^"]*)"`)
		bodies, queue := map[string]string{}, []string{"/"}
		anchors := map[string]bool{}
		for len(queue) > 0 {
			path := queue[0]
			queue = queue[1:]
			if _, seen := bodies[path]; seen {
				continue
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if w.Code != 200 {
				t.Errorf("%s %s: status %d", name, path, w.Code)
			}
			bodies[path] = w.Body.String()
			for _, m := range links.FindAllStringSubmatch(bodies[path], -1) {
				to, anchor, found := strings.Cut(m[1], "#")
				if to == "" {
					to = path
				}
				if found {
					anchors[to+"#"+anchor] = true
				}
				queue = append(queue, to)
			}
		}
		for a := range anchors {
			path, id, _ := strings.Cut(a, "#")
			if !strings.Contains(bodies[path], ` id="`+id+`"`) {
				t.Errorf("%s: no %s", name, a)
			}
		}
	}
}

func TestCountriesPage(t *testing.T) {
	h, err := New(countriesSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string][]string{
		"/":                             {`href="/countries">Countries`, `href="/events">Events`, `href="/people">People`, `href="/trends">Trends`, `class="level" href="/level"`},
		"/countries":                    {"Speedcubing by country | WCA Analysis", "median average result among each country&#39;s top 10", `<a class="more" href="/countries/fastest/333/average">`},
		"/countries/fastest/333/single": {"median single result among each country&#39;s top 10", "in seconds", `class="column north-america"`, "Fastest countries in 3x3x3 Cube, by single"},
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

func TestNotModified(t *testing.T) {
	h, err := New(testSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest("GET", "/", nil))
	for header, want := range map[string]int{
		first.Header().Get("ETag"):        304,
		"W/" + first.Header().Get("ETag"): 304, // The CDN weakens it when it compresses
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
	h, err := New(testSnapshot(), "v1", "https://example.com")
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
	h, err := New(testSnapshot(), "v1", "https://example.com")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	r := httptest.NewRequest("GET", "/", nil)
	for b.Loop() {
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
}

func TestFonts(t *testing.T) {
	h, err := New(testSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	used := regexp.MustCompile(`/fonts/[a-z0-9-]+\.woff2`).FindAllString(get("/").Body.String(), -1)
	if len(used) == 0 {
		t.Error("the page uses no fonts")
	}
	for _, path := range used {
		w := get(path)
		if w.Code != 200 || w.Header().Get("Content-Type") != "font/woff2" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Errorf("%s: status %d, headers %v", path, w.Code, w.Header())
		}
	}
	for _, path := range []string{"/fonts/missing.woff2", "/fonts/inter-LICENSE.txt", "/fonts/..%2fpage.html"} {
		if w := get(path); w.Code != 404 {
			t.Errorf("%s: status %d, want 404", path, w.Code)
		}
	}
}

func TestShareImage(t *testing.T) {
	h, err := New(testSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	body := get("/about").Body.String()
	if want := `property="og:url" content="https://example.com/about"`; !strings.Contains(body, want) {
		t.Errorf("no %q in the page", want)
	}
	found := regexp.MustCompile(`property="og:image" content="https://example\.com(/[^"]+)"`).FindStringSubmatch(body)
	if found == nil {
		t.Fatal("the page has no image")
	}
	w := get(found[1])
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("status %d, headers %v", w.Code, w.Header())
	}
	size, err := png.DecodeConfig(w.Body)
	if err != nil || size.Width != 1200 || size.Height != 630 {
		t.Errorf("image of %dx%d, error %v", size.Width, size.Height, err)
	}
}

func TestSiteIcons(t *testing.T) {
	h, err := New(testSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	home := get("/").Body.String()
	for _, icon := range []struct {
		path, kind string
		linked     bool
	}{
		{"/icon-1.png", "image/png", true},
		{"/brand-3.svg", "image/svg+xml", true},
		{"/touch-1.png", "image/png", true},
		{"/favicon.ico", "image/x-icon", false},
	} {
		w := get(icon.path)
		if w.Code != 200 || w.Header().Get("Content-Type") != icon.kind || w.Body.Len() == 0 {
			t.Errorf("%s: status %d, type %q, %d bytes", icon.path, w.Code, w.Header().Get("Content-Type"), w.Body.Len())
		}
		if icon.linked && !strings.Contains(home, `icon" href="`+icon.path+`"`) {
			t.Errorf("the page does not link %s", icon.path)
		}
	}
}
