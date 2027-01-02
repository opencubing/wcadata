package web

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

// chartData serves the CSV files built at startup. They are stored gzipped,
// like the localized pages, and sent that way to clients that accept it.
// addChartData serves the files of the charts, and the event charts of any range of years.
func addChartData(mux *http.ServeMux, rd *renderer, compressedCSV map[string][]byte, distributions map[string]*analysis.TimeDistributions) {
	for _, l := range rd.locales {
		if l.Tag != "en" && len(l.Translated) == 0 {
			continue
		}
		etag := localETag(l, rd.etag())
		mux.Handle("GET "+analysis.CSVPath(l, analysis.ChartDataPrefix), chartData(compressedCSV, etag, rd.exportDate(), l))
		prefix := analysis.ChartRangePrefix
		if l.Tag != "en" {
			prefix += strings.ToLower(l.Tag) + "/"
		}
		mux.Handle("GET "+prefix+"{event}/{period}", serveTimeDistributions(rd.templates[l.Tag], distributions, etag, l))
	}
}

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
	name := "wca-analysis-" + strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, analysis.ChartDataPrefix), ".csv"), "/", "-") + "-" + exportDate + ".csv"
	setCache(w.Header())
	w.Header().Set("ETag", etag)
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Header().Set("Content-Language", l.Tag)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	w.Header().Set("Link", fmt.Sprintf(`<%s>; rel="describedby", <https://worldcubeassociation.org/results>; rel="via"`, href(l, "/data-sources")))
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
}
