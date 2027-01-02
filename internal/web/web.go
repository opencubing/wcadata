package web

import (
	"embed"
	"fmt"
	"net/http"
	"net/mail"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/sharecard"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

//go:embed templates/*.html
var templates embed.FS

type Operator struct {
	Name         string
	PrivacyEmail string
	Country      string
}

func (o Operator) check() error {
	if o == (Operator{}) {
		return nil
	}
	address, err := mail.ParseAddress(o.PrivacyEmail)
	if strings.TrimSpace(o.Name) == "" || err != nil || address.Address != o.PrivacyEmail || strings.ContainsAny(o.PrivacyEmail, "?#%&") {
		return fmt.Errorf("set the operator name and a plain privacy email address together")
	}
	return nil
}

func New(data *snapshot.Snapshot, version, site string) (http.Handler, error) {
	return NewWithOperator(data, version, site, Operator{})
}

func NewWithOperator(data *snapshot.Snapshot, version, site string, operator Operator) (http.Handler, error) {
	site, err := siteOrigin(site)
	if err != nil {
		return nil, err
	}
	if err := operator.check(); err != nil {
		return nil, err
	}
	c, err := buildContent(data)
	if err != nil {
		return nil, err
	}
	rd, err := newRenderer(data, c, version, site, operator)
	if err != nil {
		return nil, err
	}
	pages := c.pages()
	keepTranslated(rd.locales, pages)
	b, err := newBuilder(rd, c.iconPaths())
	if err != nil {
		return nil, err
	}
	if err := b.addDistributions(c.events); err != nil {
		return nil, err
	}
	for _, p := range pages {
		if err := b.addPage(p); err != nil {
			return nil, err
		}
	}
	mux, err := newRoutes(data, c, b, pages)
	if err != nil {
		return nil, err
	}
	return withSecurityHeaders(mux), nil
}

func newRoutes(data *snapshot.Snapshot, c *content, b *builder, pages []page) (*http.ServeMux, error) {
	rd, etag := b.renderer, b.etag()
	missing, err := b.missingPages()
	if err != nil {
		return nil, err
	}
	csv, err := b.compressedCSV()
	if err != nil {
		return nil, err
	}
	painter, err := newPainter(rd.site)
	if err != nil {
		return nil, err
	}
	charts := pageCharts(pages)

	mux := http.NewServeMux()
	mux.Handle("GET /", &pageServer{renderer: rd, pages: b.pages, missing: missing, charts: charts})
	if err := addSearchRoutes(mux, b.pages, rd.site, etag, data.ExportDate); err != nil {
		return nil, err
	}
	if err := addSearchIndexes(mux, pages, data.Events, rd.locales, etag); err != nil {
		return nil, err
	}
	addShareImages(mux, painter, charts, rd.locales, etag, rd.date)
	addChartData(mux, rd, csv, distributionsOf(c.events))
	people := newPersonSearch(data, c.visits)
	mux.Handle("POST "+searchPeoplePath, people)
	for _, l := range rd.locales {
		if l.Tag == "en" || l.Translated[analysis.LevelPath] {
			addProfileRoutes(mux, c.profiles, people, rd, painter, l, c.canCompare())
		}
	}
	addEventShortcuts(mux, c.events)
	if err := addStaticRoutes(mux); err != nil {
		return nil, err
	}
	// cmd/deploy compares this body with the version it has just installed.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(rd.version))
	})
	return mux, nil
}

func newPainter(site string) (*sharecard.Painter, error) {
	icons, err := static.ReadFile("static/icons/icons-7.svg")
	if err != nil {
		return nil, err
	}
	logo, err := static.ReadFile("static/icons/brand-2.svg")
	if err != nil {
		return nil, err
	}
	painter, err := sharecard.New(site, icons, logo)
	if err != nil {
		return nil, fmt.Errorf("prepare chart images: %w", err)
	}
	return painter, nil
}

// addEventShortcuts makes addresses such as /444 lead to the page of the event.
func addEventShortcuts(mux *http.ServeMux, events []*analysis.EventPage) {
	for _, p := range events {
		if p.Event.ID != "333" && slices.Contains(analysis.FeaturedEvents, p.Event.ID) {
			mux.Handle("GET /"+p.Event.ID, http.RedirectHandler(p.Path, http.StatusMovedPermanently))
		}
	}
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Strict-Transport-Security", "max-age=31536000")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' https://static.cloudflareinsights.com; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://avatars.worldcubeassociation.org; connect-src 'self' https://www.worldcubeassociation.org https://cloudflareinsights.com; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

func send(w http.ResponseWriter, status int, body []byte) {
	setCache(w.Header())
	writeHTML(w, status, body)
}

func writeHTML(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	w.Write(body)
}

// The CDN may serve a page once more after its minute, while it gets the new one.
func setCache(h http.Header) {
	h.Set("Cache-Control", "public, max-age=0, s-maxage=60, stale-while-revalidate=600")
}
