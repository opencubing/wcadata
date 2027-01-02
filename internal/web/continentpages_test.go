package web

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestContinentPages(t *testing.T) {
	s := snapshottest.Continents()
	visits, sizes := competitionAttendance(s)
	pages, err := buildContinentPages(s, eventUses(s), visits, sizes)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 || pages[0].Path != "/countries/asia" || pages[1].Path != "/countries/north-america" {
		t.Fatalf("%d pages", len(pages))
	}
	asia := pages[0]
	if want := "119 people from 3 countries have competed, 49.6% of the world. Its countries have held 2 competitions."; asia.Intro != want {
		t.Errorf("intro %q", asia.Intro)
	}
	check := func(p *continentPage, want map[string]string) {
		t.Helper()
		checkPage(t, &countryPage{section: p.section}, want)
	}
	check(asia, map[string]string{
		"Growth":       "[[2021 119] [2022 3]]",
		"Competitions": "[[2021 1] [2022 1]]",
		"Who are its fastest people?": "[[P0 10.00 Aland] [P2 10.02 Cland] [P4 10.04 Dland] [P6 10.06 Aland] [P8 10.08 Cland] " +
			"[P10 10.10 Dland] [P12 10.12 Aland] [P14 10.14 Cland] [P16 10.16 Dland] [P18 10.18 Aland]]",
		"Which countries are the fastest?":                    "[[Aland 10.72 10.00 11.44 40] [Cland 10.74 10.02 11.46 40] [Dland 10.76 10.04 11.48 40]]",
		"How many competitors does each country have?":        "[[Cland 40 33.6%] [Dland 40 33.6%] [Aland 39 32.8%]]",
		"How close are its best results to the world's best?": "[[Cube 100.0% 10.00 seconds average P0 Aland 10.00 seconds] [Small 50.0% 10.00 seconds average P4, P6 Dland, Aland 5.00 seconds]]",
		"What do people compete in?":                          "[[Cube 100.0% 119 100.0%] [Small 2.5% 3 1.7%]]",
	})
	check(pages[1], map[string]string{
		"Competitions":                                        "",
		"Which countries are the fastest?":                    "",
		"How many competitors does each country have?":        "",
		"How close are its best results to the world's best?": "[[Small 100.0% 5.00 seconds average P1 Bland 5.00 seconds] [Cube 99.9% 10.01 seconds average P1 Bland 10.00 seconds]]",
	})
}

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
