package web

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestSearchIndex(t *testing.T) {
	h, err := New(snapshottest.Ranges(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	bodies := map[string]string{}
	for _, tc := range []struct{ index, home, prefix, country, chart string }{
		{"/search/en.json", "/", "", "Aland", "How many people compete each year?"},
		{"/search/es.json", "/es/", "/es", "España", "¿Cuántas personas compiten cada año?"},
	} {
		if !strings.Contains(get(tc.home).Body.String(), `data-index="`+tc.index+`"`) {
			t.Errorf("%s does not point to its search index", tc.home)
		}
		w := get(tc.index)
		if w.Code != 200 || w.Header().Get("Content-Type") != "application/json" || w.Header().Get("X-Robots-Tag") != "noindex" {
			t.Fatalf("%s: HTTP %d, %v", tc.index, w.Code, w.Header())
		}
		var index []searchPage
		if err := json.Unmarshal(w.Body.Bytes(), &index); err != nil {
			t.Fatal(err)
		}
		if last := index[len(index)-1].Path; last != tc.prefix+"/years/2024" {
			t.Errorf("%s ends with %s, want the oldest year", tc.index, last)
		}
		kinds := map[string]string{}
		var charts []string
		for _, p := range index {
			kinds[p.Path] = p.Kind
			if p.Kind == "country" && (len(p.Charts) > 0 || p.Path == tc.prefix+"/countries/aland" && p.Title != tc.country) {
				t.Errorf("unexpected country entry %+v", p)
			}
			body, ok := bodies[p.Path]
			if !ok {
				page := get(p.Path)
				if page.Code != 200 {
					t.Errorf("%s: HTTP %d", p.Path, page.Code)
				}
				body = page.Body.String()
				bodies[p.Path] = body
			}
			for _, c := range p.Charts {
				charts = append(charts, p.Path+"#"+c.ID+" "+c.Title)
				if c.ID == "" || c.Title == "" || !strings.Contains(body, `id="`+c.ID+`"`) {
					t.Errorf("%s has no chart %+v", p.Path, c)
				}
			}
		}
		for path, want := range map[string]string{
			"/events": "page", "/about": "page", "/years/2025": "page", "/events/333": "event",
			"/countries/aland": "country", "/level/333": "chart",
		} {
			if got := kinds[tc.prefix+path]; got != want {
				t.Errorf("%s%s is %q, want %q", tc.prefix, path, got, want)
			}
		}
		if want := tc.prefix + "/trends#competitors " + tc.chart; !slices.Contains(charts, want) {
			t.Errorf("%s: missing %q", tc.index, want)
		}
		if shared := tc.prefix + "/trends#competitions"; slices.ContainsFunc(charts, func(c string) bool { return strings.HasPrefix(c, shared+" ") }) {
			t.Errorf("%s: the competition leaders belong to People", tc.index)
		}
		r := httptest.NewRequest("GET", tc.index, nil)
		r.Header.Set("If-None-Match", w.Header().Get("ETag"))
		cached := httptest.NewRecorder()
		h.ServeHTTP(cached, r)
		if cached.Code != 304 {
			t.Errorf("%s: HTTP %d on revalidation, want 304", tc.index, cached.Code)
		}
	}
	if w := get("/search/xx.json"); w.Code != 404 {
		t.Errorf("unknown language: HTTP %d", w.Code)
	}
}
