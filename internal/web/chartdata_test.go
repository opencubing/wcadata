package web

import (
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestChartDataDownload(t *testing.T) {
	data := snapshottest.Pages()
	h, err := New(data, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string, etag string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("If-None-Match", etag)
		h.ServeHTTP(w, r)
		return w
	}
	const path = "/chart-data/events/popular.csv"
	page := get("/events", "").Body.String()
	if !strings.Contains(page, `href="`+path+`" download aria-label="Export data (CSV)"`) || strings.Contains(page, "Show as table") {
		t.Fatal("events page should offer a direct download instead of an expandable table")
	}
	w := get(path, "")
	filename := `attachment; filename="wca-analysis-events-popular-` + data.ExportDate.UTC().Format("2006-01-02") + `.csv"`
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/csv; charset=utf-8" ||
		w.Header().Get("Content-Disposition") != filename ||
		!strings.Contains(w.Header().Get("Link"), `</data-sources>; rel="describedby"`) {
		t.Fatalf("download: status %d, headers %v", w.Code, w.Header())
	}
	rows, err := csv.NewReader(w.Body).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 2 || !reflect.DeepEqual(rows[0], []string{"Event", "People"}) || !reflect.DeepEqual(rows[1], []string{"3x3x3 Cube", "40"}) {
		t.Errorf("unexpected export rows: %v", rows)
	}
	if etag := w.Header().Get("ETag"); etag == "" || get(path, etag).Code != http.StatusNotModified {
		t.Error("unchanged CSV did not revalidate")
	}
	if got := get("/chart-data/events/unknown.csv", "").Code; got != http.StatusNotFound {
		t.Errorf("unknown chart got %d, want 404", got)
	}

	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set("Accept-Encoding", "gzip")
	gzipped := httptest.NewRecorder()
	h.ServeHTTP(gzipped, r)
	if gzipped.Header().Get("Content-Encoding") != "gzip" || gzipped.Header().Get("Vary") != "Accept-Encoding" ||
		gzipped.Header().Get("ETag") == w.Header().Get("ETag") {
		t.Fatalf("gzip download: headers %v", gzipped.Header())
	}
	body, err := decompress(gzipped.Body.Bytes())
	if err != nil || string(body) != get(path, "").Body.String() {
		t.Fatalf("gzip and identity downloads must hold the same CSV: %v", err)
	}
}

func TestChartCSVQuoting(t *testing.T) {
	data, err := chart.CSV(&chart.Chart{
		Head: []string{"Person", "Change"},
		Rows: [][]string{{`A, "B"`, "+1.2%"}, {"=Example", "-2.1%"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"Person", "Change"}, {`A, "B"`, "+1.2%"}, {"'=Example", "-2.1%"}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("got %q, want %q", rows, want)
	}
}

func BenchmarkChartDataDownload(b *testing.B) {
	h, err := New(snapshottest.Pages(), "v1", "https://example.com")
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/chart-data/events/popular.csv", nil))
	}
}
