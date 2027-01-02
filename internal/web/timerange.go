package web

import (
	"bytes"
	"html/template"
	"net/http"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

func distributionsOf(events []*analysis.EventPage) map[string]*analysis.TimeDistributions {
	distributions := make(map[string]*analysis.TimeDistributions)
	for _, p := range events {
		if p.Distributions != nil {
			distributions[p.Event.ID] = p.Distributions
		}
	}
	return distributions
}

func serveTimeDistributions(t *template.Template, distributions map[string]*analysis.TimeDistributions, etag string, l locale.Locale) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		event := r.PathValue("event")
		d := distributions[event]
		w.Header().Set("Content-Language", l.Tag)
		notFound := func() {
			if l.Tag == "en" {
				http.NotFound(w, r)
			} else {
				http.Error(w, l.Text("Page not found"), http.StatusNotFound)
			}
		}
		if d == nil || l.Tag != "en" && !l.Translated["/events/"+event] {
			notFound()
			return
		}
		span, valid := d.ParsePeriod(r.PathValue("period"))
		if !valid {
			notFound()
			return
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("X-Robots-Tag", "noindex")
		if r.Header.Get("If-None-Match") == etag {
			setCache(w.Header())
			w.WriteHeader(http.StatusNotModified)
			return
		}
		var buf bytes.Buffer
		if err := t.ExecuteTemplate(&buf, "distribution-content", d.Chart(span, l)); err != nil {
			http.Error(w, l.Text("Could not render the time distribution"), http.StatusInternalServerError)
			return
		}
		send(w, http.StatusOK, buf.Bytes())
	}
}
