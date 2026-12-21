package web

import (
	"encoding/csv"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCareerDNFChartAndFullExport(t *testing.T) {
	data := sectionsSnapshot(maxBars+2, []uint32{20210101}, []testResult{
		{0, 0, 0, 900, -1, 0}, {1, 0, 0, 800, 0, 0}, {0, 0, 1, -1, -1, 0},
	})
	data.ResultValidAttempts = []uint8{2, 0, 4}
	data.PersonDNFs = make([]uint32, len(data.PersonID))
	for p := range data.PersonDNFs[:maxBars+1] {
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
	if w.Code != 200 || len(rows) != maxBars+2 {
		t.Fatalf("CSV should include everyone with at least one DNF, even beyond the bars: HTTP %d, %d rows", w.Code, len(rows))
	}
	if got := strings.Join(rows[1], ","); got != "P0,2020TE0000,4,6,40.0%" {
		t.Errorf("first CSV row = %s", got)
	}
	if got := rows[len(rows)-1][1]; got != "2020TE0020" {
		t.Errorf("last WCA ID = %s", got)
	}
}
