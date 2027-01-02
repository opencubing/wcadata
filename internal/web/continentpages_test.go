package web

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestContinentSelector(t *testing.T) {
	h, err := New(snapshottest.Continents(), "v1", "https://example.com")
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
	for _, prefix := range []string{"", "/es"} {
		names := []string{"All continents", "Asia", "North America"}
		if prefix != "" {
			names = []string{"Todos los continentes", "Asia", "América del Norte"}
		}
		paths := []string{"/countries/continents", "/countries/asia", "/countries/north-america"}
		for _, current := range append([]string{"/countries"}, paths...) {
			var want strings.Builder
			for i, path := range paths {
				mark := ""
				if path == current {
					mark = ` aria-current="page"`
				}
				fmt.Fprintf(&want, "\n<a href=\"%s%s\"%s>%s</a>", prefix, path, mark, names[i])
			}
			if !strings.Contains(get(prefix+current), want.String()) {
				t.Errorf("%s%s has no selector of continents", prefix, current)
			}
		}
	}
	for path, want := range map[string][]string{
		"/countries/asia":  {"<h1>Asia speedcubing statistics</h1>", `"BreadcrumbList"`, `href="/level/person/2020TE0000"`, `<a href="/countries/cland">Cland</a>`},
		"/countries/cland": {`<li><a href="/countries/asia">Asia</a></li>`},
		"/sitemap.xml":     {"https://example.com/countries/asia<", "https://example.com/es/countries/asia<"},
	} {
		for _, text := range want {
			if !strings.Contains(get(path), text) {
				t.Errorf("%s: no %q", path, text)
			}
		}
	}
	for path, name := range map[string]string{"/countries/asia": "Asia", "/countries/cland": "Cland", "/es/countries/north-america": "América del Norte"} {
		page := get(path)
		charts, named := strings.Count(page, `<div class="chart-head">`), strings.Count(page, name+"</span></span>\n<h2>")
		if charts == 0 || named != charts {
			t.Errorf("%s: %d of %d charts say what they are about", path, named, charts)
		}
	}
	if strings.Contains(get("/countries/north-america"), "%!") || strings.Contains(get("/ru/countries/asia"), "%!") {
		t.Error("malformed placeholder")
	}
}
