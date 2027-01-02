package web

import (
	"log"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

type missingPage struct {
	body     []byte
	language string // empty for English
}

// pageServer sends the pages that were rendered when the server started.
type pageServer struct {
	*renderer
	pages   map[string]staticPage
	missing map[string]missingPage
	charts  map[string]*chart.Chart
}

func (s *pageServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := s.pages[r.URL.Path]
	switch {
	case !ok:
		s.serveMissing(w, r)
	case r.URL.Query().Has(chartParameter):
		s.serveLinkToChart(w, r, p)
	default:
		p.serve(w, r, s.etag())
	}
}

func (s *pageServer) serveMissing(w http.ResponseWriter, r *http.Request) {
	if address := s.withOtherSlash(r.URL.Path); address != "" {
		target := *r.URL
		target.Path, target.RawPath = address, ""
		http.Redirect(w, r, target.RequestURI(), http.StatusMovedPermanently)
		return
	}
	prefix, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	missing, ok := s.missing[prefix]
	if !ok {
		missing = s.missing[""]
	}
	if missing.language != "" {
		w.Header().Set("Content-Language", missing.language)
	}
	send(w, http.StatusNotFound, missing.body)
}

// withOtherSlash gives the page that exists with a final slash more or less, or nothing.
func (s *pageServer) withOtherSlash(requested string) string {
	address, slash := strings.CutSuffix(requested, "/")
	switch {
	case slash && s.pages[address].body != nil:
		return address
	case !slash && strings.Count(address, "/") == 1 && s.pages[address+"/"].language != "":
		return address + "/"
	}
	return ""
}

func (s *pageServer) serveLinkToChart(w http.ResponseWriter, r *http.Request, p staticPage) {
	id := r.URL.Query().Get(chartParameter)
	csvPath := path.Join(analysis.ChartDataPrefix, p.address, id+".csv")
	c := s.charts[csvPath]
	if c == nil || id != c.ID {
		// An old link still opens its page. The browser keeps what comes after the #.
		http.Redirect(w, r, r.URL.Path, http.StatusFound)
		return
	}
	l := s.locales[slices.IndexFunc(s.locales, func(l locale.Locale) bool { return l.Tag == p.language })]
	if l.Tag != "en" {
		c = chart.Localize(l, c)
	}
	tags := s.picture(p.share, l, analysis.CSVPath(l, csvPath), c).about(l, c)
	shared, err := p.withTags(s.templates[l.Tag], tags)
	if err != nil {
		log.Printf("share %s: %v", r.URL.Path, err)
		p.serve(w, r, s.etag())
		return
	}
	shared.serve(w, r, strings.TrimSuffix(s.etag(), `"`)+"-"+id+`"`)
}
