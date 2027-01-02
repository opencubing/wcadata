package web

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func profileSnapshot() *snapshot.Snapshot {
	dates := []uint32{20200103, 20200116, 20220309}
	results := []testResult{
		{0, 0, 0, 950, 1200, 0},
		{0, 0, 0, 960, 1250, 0},
		{0, 0, 0, 900, -1, 0},
		{1, 0, 0, 400, 500, 0},
		{0, 1, 0, -2, 0, 0},
		{0, 2, 0, 800, 1000, 0},
		{0, 2, 1, 900, 1000, 0},
		{0, 2, 2, 1100, 1400, 0},
		{1, 0, 1, -1, 0, 0},
		{1, 2, 1, 600, 700, 0},
		{1, 0, 32, -1, 0, 0},
	}
	for p := 3; p < 32; p++ {
		results = append(results, testResult{0, 2, p, 1200 + p*10, 1500 + p*10, 0})
	}
	s := sectionsSnapshot(34, dates, results)
	for i := range s.PersonID {
		s.PersonID[i] = snapshot.PersonID([]byte(fmt.Sprintf("2020TEST%02d", i+1)))
	}
	s.ExportDate = time.Date(2022, time.June, 1, 0, 0, 0, 0, time.UTC)
	return s
}

func TestCubingProfile(t *testing.T) {
	h, err := New(profileSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path     string
		status   int
		location string
		want     []string
	}{
		{"/level", 200, "", []string{`<h1 id="profile-title">Cubing Profile`, `action="/level/search"`}},
		{"/level/search?page=%202020test01%20", 303, "/level/person/2020TEST01", nil},
		{"/level/search?page=nope", 400, "", []string{`aria-invalid="true"`}},
		{"/level/person/2020TEST99", 404, "", []string{"not in the current results export"}},
		{"/level/person/2020TEST01", 200, "", []string{
			`data-avatar="2020TEST01"`, `id="world-position"`, `id="progress"`, `id="recent-form"`,
			`class="position-photo"`, `aria-label="P0, 10.00 seconds, 6.2% match or beat it"`,
			`href="/level/person/2020TEST01/222#event-view"`, "2 of 32 competitors match or beat this result",
			"<dt>Competitions</dt><dd>3</dd>", "<dt>Countries visited</dt><dd>1</dd>", "Busiest year: 2020 (competitions: 2).",
		}},
		{"/level/person/2020TEST01/222", 200, "", []string{"5.00 s", "not enough comparable data"}},
		{"/level/person/2020TEST01/444", 404, "", []string{"no valid result in that event"}},
		{"/chart-data/level/person/2020TEST01/position-333.csv", 200, "", []string{"10.00 seconds,6.2%,2,32,Profile best\n"}},
		{"/chart-data/level/person/2020TEST01/progress-333.csv", 200, "", []string{"2020-01-03,12.00 seconds\n2022-03-09,10.00 seconds\n"}},
		{"/chart-data/level/person/2020TEST01/recent-333.csv", 200, "", []string{"2022-03-09,10.00 seconds,10.00 seconds,0.0%\nSome,2020-01-03,12.00 seconds,10.00 seconds,20.0%\n"}},
		{"/chart-data/level/person/2020TEST01/years.csv", 200, "", []string{"Year,Competitions\n2020,2\n2021,0\n2022,1\n"}},
		{"/chart-data/level/person/2020TEST01/events.csv", 200, "", []string{"Event,2020,2021,2022\nCube,2,0,1\nSmall,1,0,0\n"}},
		{"/chart-data/level/person/2020TEST01/none.csv", 404, "", nil},
		{"/chart-data/level/person/2020TEST01/position-222.csv", 404, "", nil},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.status || w.Header().Get("Location") != tc.location {
				t.Fatalf("got %d and location %q, want %d and %q", w.Code, w.Header().Get("Location"), tc.status, tc.location)
			}
			if strings.HasPrefix(tc.path, "/level/search") &&
				(w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("ETag") != "") {
				t.Errorf("profile lookup can be cached: %v", w.Header())
			}
			if strings.HasPrefix(tc.path, "/chart-data/level/person/") && tc.status == 200 &&
				w.Header().Get("X-Robots-Tag") != "noindex" {
				t.Error("a personal CSV is missing its noindex directive")
			}
			for _, want := range tc.want {
				if !strings.Contains(w.Body.String(), want) {
					t.Errorf("missing %q", want)
					if strings.HasSuffix(tc.path, ".csv") {
						t.Log(w.Body.String())
					}
				}
			}
		})
	}
}

func TestYearlyStanding(t *testing.T) {
	var results []testResult
	// The first person is the 10th of 200 in one year and the best in the next, with others at the same time.
	for p := range 200 {
		first, second := 1000+p, 900+p
		if p == 0 {
			first, second = 1009, 901
		}
		results = append(results, testResult{competition: 0, person: p, single: first, average: first}, testResult{competition: 1, person: p, single: second, average: second})
	}
	data := sectionsSnapshot(200, []uint32{20200301, 20210301}, results)
	index, err := newProfileIndex(data)
	if err != nil {
		t.Fatal(err)
	}
	view, ok := index.build(0, "333", locale.Locale{Tag: "en"})
	if !ok || view.Yearly == nil {
		t.Fatal("missing chart")
	}
	want := [][]string{{"2020", "5.0%", "10", "200"}, {"2021", "1.0%", "2", "200"}}
	if !slices.EqualFunc(view.Yearly.Rows, want, slices.Equal) {
		t.Errorf("got %v, want %v", view.Yearly.Rows, want)
	}
}

func TestProfileChartsSayWhoTheyAreAbout(t *testing.T) {
	h, err := New(profileSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/level/person/2020TEST01", nil))
	page := w.Body.String()
	charts := strings.Count(page, `<div class="chart-head">`)
	inEvent := strings.Count(page, `<span>P0 <span aria-hidden="true">&middot;</span> `)
	career := strings.Count(page, `<span>P0</span></span>`)
	if charts != 5 || inEvent != 3 || career != 2 {
		t.Errorf("%d charts: %d name the person and the event, and %d only the person", charts, inEvent, career)
	}
}

func TestEnglishPagesAndProfilesAreCompressed(t *testing.T) {
	h, err := New(profileSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/people", "/level/person/2020TEST01"} {
		get := func(coding, tag string) *httptest.ResponseRecorder {
			r := httptest.NewRequest(http.MethodGet, path, nil)
			r.Header.Set("Accept-Encoding", coding)
			r.Header.Set("If-None-Match", tag)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			return w
		}
		plain, gzipped := get("identity", ""), get("gzip", "")
		body, err := decompress(gzipped.Body.Bytes())
		if err != nil || gzipped.Header().Get("Content-Encoding") != "gzip" || !bytes.Equal(body, plain.Body.Bytes()) {
			t.Fatalf("%s: gzip and identity must hold the same page: %v", path, err)
		}
		tag := gzipped.Header().Get("ETag")
		if tag == plain.Header().Get("ETag") || gzipped.Header().Get("Vary") != "Accept-Encoding" {
			t.Errorf("%s: the two forms must be told apart: %v", path, gzipped.Header())
		}
		if w := get("gzip", tag); w.Code != http.StatusNotModified {
			t.Errorf("%s: HTTP %d on revalidation, want 304", path, w.Code)
		}
	}
}

func TestProfileSharedCompetitions(t *testing.T) {
	h, err := New(profileSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	section := func(path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		_, contents, found := strings.Cut(w.Body.String(), `id="shared-competitions"`)
		if w.Code != http.StatusOK || !found {
			t.Fatalf("%s: expected a profile with shared competitions, status %d", path, w.Code)
		}
		contents, _, _ = strings.Cut(contents, "</section>")
		return contents
	}
	const person = "/level/person/2020TEST01"
	for _, path := range []string{person, person + "/222"} {
		html := section(path)
		if !strings.Contains(html, "32 other competitors") || strings.Count(html, `<a href="/level/person/`) != 12 ||
			strings.Contains(html, `href="`+person+`"`) || !strings.Contains(html, `href="`+person+`/shared"`) {
			t.Fatalf("%s: wrong total, preview length, self-link or missing full list link", path)
		}
		if strings.Contains(html, "data-avatar=") {
			t.Fatalf("%s: peers must not trigger automatic avatar requests", path)
		}
		first := strings.Index(html, `href="/level/person/2020TEST02"`)
		next := strings.Index(html, `href="/level/person/2020TEST03"`)
		if first < 0 || next <= first || !strings.Contains(html[first:next], "At 2 of the same competitions") ||
			!strings.Contains(html[first:next], "Last competition in common: Some (Mar 2022)") {
			t.Fatalf("%s: expected two shared competitions with the first peer, regardless of event, DNF or duplicate rows", path)
		}
	}
	if html := section("/level/person/2020TEST33"); !strings.Contains(html, `href="`+person+`"`) || strings.Contains(html, "View all") {
		t.Fatal("a small overlap should show the linked profile without a full list link")
	}
	if html := section("/level/person/2020TEST34"); !strings.Contains(html, "No shared competitions") {
		t.Fatal("missing empty state")
	}
}

func TestSharedCompetitorsDirectory(t *testing.T) {
	h, err := New(profileSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	const dir = "/level/person/2020TEST01/shared"
	for _, tc := range []struct {
		path, location string
		code, peers    int
		want, absent   []string
	}{
		{dir, "", 200, 30, []string{`rel="next" href="` + dir + `?page=2"`, "Showing 1 to 30 of 32 competitors", "2020TEST02", "2020TEST31", `name="page" min="1" max="2"`}, []string{`rel="prev"`, "2020TEST32"}},
		{dir + "?page=2", "", 200, 2, []string{`rel="prev" href="` + dir + `"`, "Showing 31 to 32 of 32 competitors", "2020TEST32", "2020TEST33"}, []string{`rel="next"`, "2020TEST31"}},
		{dir + "?page=1", dir, 301, 0, nil, nil},
		{"/level/person/2020test01/shared?page=2", dir + "?page=2", 301, 0, nil, nil},
		{"/level/person/2020TEST34/shared", "", 200, 0, []string{"No shared competitions"}, []string{`class="profile-pagination"`}},
		{"/level/person/2020TEST34/shared?page=2", "", 404, 0, nil, nil},
		{dir + "?page=99999999999999999999", "", 404, 0, nil, nil},
		{dir + "?page=0", "", 404, 0, nil, nil},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.code || w.Header().Get("Location") != tc.location {
				t.Fatalf("got %d and location %q, want %d and %q", w.Code, w.Header().Get("Location"), tc.code, tc.location)
			}
			html := w.Body.String()
			if strings.Contains(html, "data-avatar=") || strings.Contains(html, `src="/profile-3.js"`) {
				t.Fatal("directory pages must not trigger automatic avatar requests")
			}
			if w.Code == http.StatusOK && (w.Header().Get("X-Robots-Tag") != "noindex" ||
				w.Header().Get("ETag") == "" || !strings.Contains(w.Header().Get("Cache-Control"), "s-maxage=")) {
				t.Fatal("directory pages must be cacheable without being indexed")
			}
			_, list, _ := strings.Cut(html, `<ul class="profile-peers">`)
			list, _, _ = strings.Cut(list, "</ul>")
			flags := strings.Count(list, `<title>Aland</title><use href="/icons-7.svg#es"/>`) + strings.Count(list, `<title>Bland</title><use href="/icons-7.svg#mx"/>`)
			if flags != tc.peers {
				t.Errorf("got %d flags, want %d", flags, tc.peers)
			}
			if count := strings.Count(list, `<a href="/level/person/2020TEST`); w.Code == http.StatusOK && count != tc.peers {
				t.Errorf("got %d peer links, want %d", count, tc.peers)
			}
			for _, want := range tc.want {
				if !strings.Contains(html, want) {
					t.Errorf("missing %q", want)
				}
			}
			for _, absent := range tc.absent {
				if strings.Contains(html, absent) {
					t.Errorf("unexpected %q", absent)
				}
			}
		})
	}
}

func BenchmarkCubingProfile(b *testing.B) {
	h, err := New(profileSnapshot(), "v1", "https://example.com")
	if err != nil {
		b.Fatal(err)
	}
	for _, path := range []string{"/level/person/2020TEST01", "/level/person/2020TEST01/shared"} {
		b.Run(path, func(b *testing.B) {
			request := httptest.NewRequest(http.MethodGet, path, nil)
			for range b.N {
				h.ServeHTTP(httptest.NewRecorder(), request)
			}
		})
	}
}
