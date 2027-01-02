package web

import (
	"encoding/csv"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestCareerDNFChartAndFullExport(t *testing.T) {
	data := snapshottest.Build(analysis.MaxBars+2, []uint32{20210101}, []snapshottest.Result{
		{Event: 0, Competition: 0, Person: 0, Single: 900, Average: -1, Flags: 0}, {Event: 1, Competition: 0, Person: 0, Single: 800, Average: 0, Flags: 0}, {Event: 0, Competition: 0, Person: 1, Single: -1, Average: -1, Flags: 0},
	})
	data.ResultValidAttempts = []uint8{2, 0, 4}
	data.PersonDNFs = make([]uint32, len(data.PersonID))
	for p := range data.PersonDNFs[:analysis.MaxBars+1] {
		data.PersonDNFs[p] = 1
	}
	data.PersonDNFs[0] = 4
	h, err := New(data, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/people", nil))
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(body, `id="dnfs"`) || !strings.Contains(body, "40.0% of 10 attempts started") {
		t.Fatalf("DNF chart or tooltip is missing (HTTP %d)", w.Code)
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/chart-data/people/dnfs.csv", nil))
	rows, err := csv.NewReader(w.Body).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || len(rows) != analysis.MaxBars+2 {
		t.Fatalf("CSV should include everyone with at least one DNF, even beyond the bars: HTTP %d, %d rows", w.Code, len(rows))
	}
	if got := strings.Join(rows[1], ","); got != "P0,2020TE0000,4,6,40.0%" {
		t.Errorf("first CSV row = %s", got)
	}
	if got := rows[len(rows)-1][1]; got != "2020TE0020" {
		t.Errorf("last WCA ID = %s", got)
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/es/people", nil))
	for _, want := range []string{
		"<h1>Quiénes compiten en speedcubing</h1>", "¿Quién acumula más DNF?", "40,0\u202f% de 10 intentos iniciados",
		`href="/chart-data/es/people/dnfs.csv"`, `hreflang="en" href="https://example.com/people"`,
	} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("Spanish competitor page missing %q (HTTP %d)", want, w.Code)
		}
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/chart-data/es/people/dnfs.csv", nil))
	localized, err := csv.NewReader(w.Body).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || len(localized) != len(rows) || localized[0][0] != "Competidor" {
		t.Fatalf("Spanish export should have localized headings and retain every row (HTTP %d)", w.Code)
	}
	if w.Header().Get("Content-Language") != "es" || !strings.Contains(w.Header().Get("Link"), "</es/data-sources>") {
		t.Errorf("Spanish download lost its language or localized attribution: %v", w.Header())
	}
	for i, row := range localized[1:] {
		if strings.Join(row, ",") != strings.Join(rows[i+1], ",") {
			t.Fatalf("Spanish export changed row %d: %v != %v", i+1, row, rows[i+1])
		}
	}
}
