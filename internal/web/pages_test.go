package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestCompetitionLeadersOnPeople(t *testing.T) {
	h, err := New(snapshottest.Build(2, []uint32{20210101, 20220101}, []snapshottest.Result{
		{Event: 0, Competition: 0, Person: 0, Single: 800, Average: 900, Flags: snapshot.FirstRound},
		{Event: 0, Competition: 0, Person: 0, Single: 850, Average: 950, Flags: snapshot.FinalRound},
		{Event: 1, Competition: 0, Person: 0, Single: 500, Average: 550, Flags: 0},
		{Event: 0, Competition: 1, Person: 0, Single: 900, Average: 950, Flags: 0},
		{Event: 0, Competition: 1, Person: 1, Single: 950, Average: 1000, Flags: 0},
	}), "v1", "https://example.com")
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
	if !strings.Contains(get("/"), `href="/people#competitions"`) {
		t.Error("the homepage does not link to the competition leaders")
	}
	if !strings.Contains(get("/people"), `href="/chart-data/people/competitions.csv"`) || strings.Contains(get("/trends"), `id="competitions"`) {
		t.Error("the competition leaders must be on People only")
	}
	got := get("/chart-data/people/competitions.csv")
	if want := "Person,Competitions,Country\nP0,2,Aland\nP1,1,Bland\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if get("/chart-data/people/competitions.csv") != got {
		t.Error("Trends and People should show the same attendance totals")
	}
}

func TestMenuAndTabs(t *testing.T) {
	h, err := New(snapshottest.Pages(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string][]string{
		"/": {"<div class=\"header-item\">\n<a href=\"/events\">Events</a>", `<a href="/events#popular">Participation by event</a>`, `<a href="/people#times">Competitions per person</a>`,
			`<a href="/about#methodology">`, `<a href="/" aria-current="page">All years</a>`, `<h2>Main events</h2>`, `<li><a href="/events/333">3x3x3</a></li>`, "Competitors</h2>", "Competitions</h2>"},
		"/events": {`id="blindfolded"`, `id="popular"`},
		"/about":  {"June 15, 2022", "Methodology"},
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
	h.ServeHTTP(w, httptest.NewRequest("GET", "/events/magic", nil))
	if w.Code != 404 {
		t.Errorf("an event that is not held has status %d", w.Code)
	}
}

func TestBarLinks(t *testing.T) {
	h, err := New(snapshottest.Pages(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: status %d", path, w.Code)
		}
		return w.Body.String()
	}
	for path, want := range map[string][]string{
		"/events":          {`<a href="/events/333" aria-label="3x3x3 Cube: 40">`, `href="/icons-7.svg#333"`},
		"/people":          {`<a href="https://www.worldcubeassociation.org/persons/2020TE0000" aria-label="P0: 2">`, `href="/icons-7.svg#es"`, `<li class="north-america" data-group="north-america">North America</li>`},
		"/countries/aland": {`class="icon" aria-hidden="true"><use href="/icons-7.svg#es"/>`, `class="column faint"`, "2022 data are year to date."},
		"/icons-7.svg":     {`<symbol id="333"`, `<symbol id="333mbf"`, `<symbol id="es"`, `<symbol id="mx"`, `<symbol id="chart-people-times"`, `<symbol id="chart-people-events"`, `<symbol id="chart-trends-gender"`, `<symbol id="chart-country-held"`},
	} {
		body := get(path)
		for _, text := range want {
			if !strings.Contains(body, text) {
				t.Errorf("%s: no %q", path, text)
			}
		}
	}
	if body := get("/events"); strings.Contains(body, `href="/events/magic"`) {
		t.Error("an event that is not held has a link")
	}
}
