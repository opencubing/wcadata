package web

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

const (
	chartDataPrefix  = "/chart-data/"
	chartRangePrefix = "/chart-range/"
)

func chartCSV(c *chart) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(c.Head); err != nil {
		return nil, err
	}
	row := make([]string, len(c.Head))
	for _, values := range c.Rows {
		if len(values) != len(row) {
			return nil, fmt.Errorf("row has %d fields, expected %d", len(values), len(row))
		}
		for i, value := range values {
			row[i] = csvCell(value)
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func csvCell(value string) string {
	// CSV quoting does not stop spreadsheets from evaluating a cell as a formula.
	text := strings.TrimSpace(value)
	if text == "" || !strings.ContainsRune("=+-@", rune(text[0])) {
		return value
	}
	if text[0] == '+' || text[0] == '-' {
		number := strings.TrimSuffix(text, "%")
		if number == text {
			number = strings.TrimSuffix(text, " pp")
		}
		if _, err := strconv.ParseFloat(number, 64); err == nil {
			return value
		}
	}
	return "'" + value
}

// chartData serves the CSV files built at startup. They are stored gzipped,
// like the localized pages, and sent that way to clients that accept it.
func chartData(compressed map[string][]byte, etag, exportDate string, l locale.Locale) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, ok := compressed[r.URL.Path]
		if !ok {
			if l.Tag == "en" {
				http.NotFound(w, r)
			} else {
				w.Header().Set("Content-Language", l.Tag)
				http.Error(w, l.Text("Page not found"), http.StatusNotFound)
			}
			return
		}
		w.Header().Add("Vary", "Accept-Encoding")
		if acceptsGzip(r.Header.Values("Accept-Encoding")) {
			// ServeContent ignores ranges once Content-Encoding is set.
			w.Header().Set("Content-Encoding", "gzip")
			serveCSV(w, r, body, strings.TrimSuffix(etag, `"`)+`-gzip"`, exportDate, l)
			return
		}
		body, err := decompress(body)
		if err != nil {
			http.Error(w, l.Text("Could not export chart"), http.StatusInternalServerError)
			return
		}
		serveCSV(w, r, body, etag, exportDate, l)
	}
}

func serveCSV(w http.ResponseWriter, r *http.Request, body []byte, etag, exportDate string, l locale.Locale) {
	name := "wca-analysis-" + strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, chartDataPrefix), ".csv"), "/", "-") + "-" + exportDate + ".csv"
	setCache(w.Header())
	w.Header().Set("ETag", etag)
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Header().Set("Content-Language", l.Tag)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	w.Header().Set("Link", fmt.Sprintf(`<%s>; rel="describedby", <https://worldcubeassociation.org/results>; rel="via"`, href(l, "/data-sources")))
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
}
