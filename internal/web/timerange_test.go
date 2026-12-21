package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func rangeSnapshot() *snapshot.Snapshot {
	var results []testResult
	for p := range 100 {
		results = append(results, testResult{0, 0, p, 1000, 1000, 0})
		if p < 80 {
			results = append(results, testResult{0, 1, p, 900, 900, 0})
		}
		results = append(results, testResult{0, 1, 100 + p, 1200, 1200, 0})
	}
	results = append(results, testResult{0, 2, 0, 800, 800, 0}, testResult{0, 2, 200, 1600, 1600, 0}, testResult{0, 2, 201, -1, -2, 0})
	s := sectionsSnapshot(202, []uint32{20240101, 20250101, 20260101}, results)
	s.ExportDate = time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	return s
}

func TestTimeDistributionRange(t *testing.T) {
	h, err := New(rangeSnapshot(), "test-range", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		path string
		code int
		want string
	}{
		{"/events/333", 200, "All time (2024 to 2026)."},
		{"/events/333", 200, "80 of 201 competitors (39.8%) averaged under 10 seconds."},
		{"/events/333", 200, `id="barriers-2025"`},
		{"/chart-range/333/2024-2025", 200, `href="/chart-data/events/333/time-distribution-2024-2025.csv"`},
		{"/chart-range/333/2024-2025", 200, "Period: 2024 to 2025."},
		{"/chart-range/333/2024-2025", 200, "80 of 200 competitors (40.0%) averaged under 10 seconds."},
		{"/chart-range/333/2026-2026", 200, "Fewer than 100 competitors"},
		{"/chart-range/333/2025-2024", 404, "404"},
		{"/chart-range/333/2023-2025", 404, "404"},
		{"/chart-range/222/2024-2025", 404, "404"},
		{"/chart-data/events/333/time-distribution.csv", 200, "Under 17 s,100.0%,201,201\n"},
		{"/chart-data/events/333/time-distribution-2024-2025.csv", 200, "Under 10 s,40.0%,80,200\nUnder 11 s,50.0%,100,200\nUnder 13 s,100.0%,200,200\n"},
		{"/chart-data/events/333/barriers-2025.csv", 200, "Under 10 s,44.4%,80,180\n"},
		{"/chart-data/events/333/time-distribution-2026-2026.csv", 404, "404"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if w.Code != tt.code || !strings.Contains(w.Body.String(), tt.want) {
			t.Errorf("%s: got status %d, want %d with %q", tt.path, w.Code, tt.code, tt.want)
		}
	}
}

func BenchmarkTimeDistributionFragment(b *testing.B) {
	h, err := New(rangeSnapshot(), "test-range", "https://example.com")
	if err != nil {
		b.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/chart-range/333/2024-2025", nil)
	for b.Loop() {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			b.Fatal(w.Code)
		}
	}
}
