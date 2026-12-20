package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSectionInsights(t *testing.T) {
	dates := []uint32{20230101, 20230101, 20230401, 20230402, 20240101, 20250101}
	var results []testResult
	for p := range 200 {
		single := -1
		if p < 100 {
			single = 1000
		}
		results = append(results, testResult{0, 0, p, single, single, 0}, testResult{0, 0, p, single, single, 0})
		if p < 50 {
			results = append(results, testResult{1, 0, p, 800, 800, 0}, testResult{0, 2, p, 1000, 1000, 0})
		} else if p < 100 {
			results = append(results, testResult{1, 3, p, 800, 800, 0})
		} else if p < 125 {
			results = append(results, testResult{0, 2, p, -1, -1, 0})
		}
		if p >= 125 {
			results = append(results, testResult{0, 1, p, -1, -1, 0})
		}
		results = append(results, testResult{0, 4, p, 1000, 1000, 0}, testResult{0, 5, p, 1000, 1000, 0})
	}
	results = append(results, testResult{1, 5, 0, 800, 800, 0})
	s := sectionsSnapshot(200, dates, results)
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

func TestCalendarBalance(t *testing.T) {
	var dates []uint32
	var hosts []uint16
	var sizes []int
	for year := 2022; year <= 2025; year++ {
		for month := 1; month <= 12; month++ {
			for day := 1; day <= 20; day++ {
				dates = append(dates, uint32(year*10000+month*100+day))
				if day <= 2 {
					hosts, sizes = append(hosts, 0), append(sizes, 20)
				} else if month <= 3 && day <= 10 {
					hosts, sizes = append(hosts, 1), append(sizes, 80)
				} else {
					hosts, sizes = append(hosts, 1), append(sizes, 0)
				}
			}
		}
	}
	s := sectionsSnapshot(0, dates, nil)
	s.FirstYear, s.LastYear = 2022, 2025
	s.CompetitionCountry = hosts
	s.ExportDate = time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC)
	c := calendarBalance(s, sizes)
	if c == nil {
		t.Fatal("no calendar concentration chart")
	}
	if got := fmt.Sprint(c.Rows); got != "[[Aland 25.0% 18 72] [Bland 100.0% 72 72]]" {
		t.Errorf("calendar must count competitions, not people or unfinished months: %s", got)
	}
}
