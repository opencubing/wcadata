package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestSectionInsights(t *testing.T) {
	dates := []uint32{20230101, 20230101, 20230401, 20230402, 20240101, 20250101}
	var results []snapshottest.Result
	for p := range 200 {
		single := -1
		if p < 100 {
			single = 1000
		}
		results = append(results, snapshottest.Result{Event: 0, Competition: 0, Person: p, Single: single, Average: single, Flags: 0}, snapshottest.Result{Event: 0, Competition: 0, Person: p, Single: single, Average: single, Flags: 0})
		if p < 50 {
			results = append(results, snapshottest.Result{Event: 1, Competition: 0, Person: p, Single: 800, Average: 800, Flags: 0}, snapshottest.Result{Event: 0, Competition: 2, Person: p, Single: 1000, Average: 1000, Flags: 0})
		} else if p < 100 {
			results = append(results, snapshottest.Result{Event: 1, Competition: 3, Person: p, Single: 800, Average: 800, Flags: 0})
		} else if p < 125 {
			results = append(results, snapshottest.Result{Event: 0, Competition: 2, Person: p, Single: -1, Average: -1, Flags: 0})
		}
		if p >= 125 {
			results = append(results, snapshottest.Result{Event: 0, Competition: 1, Person: p, Single: -1, Average: -1, Flags: 0})
		}
		results = append(results, snapshottest.Result{Event: 0, Competition: 4, Person: p, Single: 1000, Average: 1000, Flags: 0}, snapshottest.Result{Event: 0, Competition: 5, Person: p, Single: 1000, Average: 1000, Flags: 0})
	}
	results = append(results, snapshottest.Result{Event: 1, Competition: 5, Person: 0, Single: 800, Average: 800, Flags: 0})
	s := snapshottest.Build(200, dates, results)
	s.ExportDate = time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC)
	h, err := New(s, "test", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"/chart-data/events/debut-events.csv":      "3x3,100.0%,200,200\n2x2,50.0%,50,100\n",
		"/chart-data/people/debut-return.csv":      "No valid single,25.0%,25,100\nValid single,50.0%,50,100\n",
		"/chart-data/trends/visits-per-person.csv": "2023,2.00,400,200\n2024,1.00,200,200\n",
		"/events": `<a href="#debut-events" data-chart="debut-events"`,
		"/people": `<a href="#debut-return" data-chart="debut-return"`,
		"/trends": `<a href="#visits-per-person" data-chart="visits-per-person"`,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: status %d, want content %q", path, w.Code, want)
		}
		if strings.Contains(path, ".csv") && strings.Contains(w.Body.String(), "2025,") {
			t.Errorf("%s: included the unfinished year", path)
		}
	}
}
