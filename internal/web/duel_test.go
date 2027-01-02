package web

import (
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestDuel(t *testing.T) {
	index, err := newProfileIndex(buildSnapshot(3, []uint32{20200103, 20210116, 20220309}, []testResult{
		{0, 0, 0, 900, 1000, 0},
		{0, 0, 1, 1100, 1250, 0},
		{0, 1, 0, 700, -1, 0},
		{0, 1, 1, 1000, 1100, 0},
		{0, 2, 0, 850, 900, 0},
		{0, 2, 1, 700, 800, 0},
		{0, 2, 2, 700, 0, 0},
		{1, 0, 0, 300, 0, 0},
		{1, 0, 1, 400, 500, 0},
	}))
	if err != nil {
		t.Fatal(err)
	}
	d, ok := index.duel([2]int{0, 1}, "", locale.Locale{Tag: "en"})
	if !ok || d.Progress == nil || d.Meetings == nil || d.Gaps == nil {
		t.Fatalf("missing charts: %+v", d)
	}
	for _, tc := range []struct {
		chart *chart.Chart
		want  [][]string
	}{
		{d.Progress, [][]string{{"2020", "10.00", "12.50"}, {"2021", "10.00", "11.00"}, {"2022", "9.00", "8.00"}}},
		// The first person has a DNF at the second competition.
		{d.Meetings, [][]string{
			{"Some", "1.00", "2022-03-09", "9.00 seconds", "8.00 seconds"},
			{"Some", "2.50", "2020-01-03", "10.00 seconds", "12.50 seconds"},
		}},
		// Only one of them has an average in the second event.
		{d.Gaps, [][]string{
			{"Cube", "11.1%", "P1", "average", "9.00 seconds", "8.00 seconds"},
			{"Small", "25.0%", "P0", "single", "3.00 seconds", "4.00 seconds"},
		}},
	} {
		if !slices.EqualFunc(tc.chart.Rows, tc.want, slices.Equal) {
			t.Errorf("%s: got %v, want %v", tc.chart.Name, tc.chart.Rows, tc.want)
		}
		if len(tc.chart.Head) != len(tc.want[0]) {
			t.Errorf("%s: header %v", tc.chart.Name, tc.chart.Head)
		}
	}
	if d, ok := index.duel([2]int{0, 2}, "333", locale.Locale{Tag: "en"}); !ok || d.Gaps != nil || d.Meetings == nil {
		t.Errorf("one event in common: %+v", d)
	}
	if _, ok := index.duel([2]int{0, 2}, "222", locale.Locale{Tag: "en"}); ok {
		t.Error("compared an event that only one of them has")
	}
}

func TestDuelRoutes(t *testing.T) {
	h, err := New(snapshottest.Profiles(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	const start = "/level/compare/2020TEST01"
	for _, tc := range []struct {
		method, path, typed string
		status              int
		location, contains  string
	}{
		{"GET", start, "", 200, "", `method="post"`},
		{"GET", start + "/2020TEST02", "", 200, "", `href="/chart-data/level/compare/2020TEST01/2020TEST02/meetings-333.csv"`},
		{"GET", "/es" + start + "/2020TEST02", "", 200, "", `lang="es"`},
		{"GET", start + "/2020test02/333", "", 301, start + "/2020TEST02/333", ""},
		{"GET", start + "/2020TEST01", "", 404, "", ""},
		{"GET", start + "/2020TEST99", "", 404, "", ""},
		{"GET", start + "/2020TEST02/none", "", 404, "", ""},
		{"GET", "/chart-data" + start + "/2020TEST02/meetings-333.csv", "", 200, "", "2022-03-09"},
		{"GET", "/chart-data" + start + "/2020TEST02/meetings-222.csv", "", 404, "", ""},
		{"GET", "/chart-data" + start + "/2020TEST02/none.csv", "", 404, "", ""},
		{"POST", start, "2020test02", 303, start + "/2020TEST02", ""},
		{"POST", start, "2020TEST01", 200, "", "Nobody else matches."},
		{"POST", start, "<b>", 200, "", "&lt;b&gt;"},
		{"POST", start, strings.Repeat("a", 5000), 404, "", ""},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(url.Values{"person": {tc.typed}}.Encode()))
		if tc.method == "POST" {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		name := tc.method + " " + tc.path
		if w.Code != tc.status || w.Header().Get("Location") != tc.location || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s %.20q: HTTP %d to %q", name, tc.typed, w.Code, w.Header().Get("Location"))
		}
		if tc.status == 200 && w.Header().Get("X-Robots-Tag") != "noindex" {
			t.Errorf("%s can be indexed", name)
		}
		if tc.method == "POST" && w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s %.20q can be cached", name, tc.typed)
		}
	}
}
