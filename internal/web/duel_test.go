package web

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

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
