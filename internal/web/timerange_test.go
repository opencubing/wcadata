package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestTimeDistributionRange(t *testing.T) {
	h, err := New(snapshottest.Ranges(), "test-range", "https://example.com")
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

func TestLocalizedTimeDistributionFragment(t *testing.T) {
	data := snapshottest.Ranges()
	data.Events[0].Name = "3x3x3 Cube"
	h, err := New(data, "test-range-es", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		code int
		want string
	}{
		{"/es/events/333", 200, `data-event="es/333"`},
		{"/es/events/333", 200, "<title>Estadísticas de 3×3: tiempos y percentiles | WCA Analysis</title>"},
		{"/es/events/333", 200, `hreflang="en" href="https://example.com/events/333"`},
		{"/chart-range/es/333/2024-2025", 200, "80 de 200 competidores (40,0\u202f%) bajaron de 10 segundos de promedio."},
		{"/chart-range/es/333/2024-2025", 200, `href="/chart-data/es/events/333/time-distribution-2024-2025.csv"`},
		{"/chart-range/es/333/2026-2026", 200, "Menos de 100 competidores"},
		{"/chart-range/es/333/2025-2024", 404, "No encontramos la página"},
		{"/chart-data/es/events/333/time-distribution-2024-2025.csv", 200, "Menos de 10 s,40.0%,80,200\n"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.code || w.Header().Get("Content-Language") != "es" || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("%s: got HTTP %d, want %d with %q and Content-Language: es", tc.path, w.Code, tc.code, tc.want)
		}
	}
}

func BenchmarkTimeDistributionFragment(b *testing.B) {
	h, err := New(snapshottest.Ranges(), "test-range", "https://example.com")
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
