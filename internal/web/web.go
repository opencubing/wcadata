// Package web renders the pages of the site from a snapshot.
package web

import (
	"bytes"
	"cmp"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

//go:embed page.html home.html countries.html section.html about.html
var templates embed.FS

// The names carry the version of each font because browsers keep them for good.
//
//go:embed fonts/*.woff2
var fonts embed.FS

// Other sites keep a copy of the image: a changed file needs a new name.
//
//go:embed share-1.png
var shareImage []byte

// page is what the templates show.
type page struct {
	Title      string
	Version    string
	Canonical  string // empty when the page does not exist
	Site       string // where the site is, such as https://example.com
	path       string // if it is not the canonical one
	ExportDate string
	Home       *home    // only on the front page and its variants
	Countries  *fastest // only on its pages
	Charts     *section // only on the pages of charts
	About      bool

	Section string // text of the menu that is current
	Menu    []menuItem
	Level   *link // the button, or nil if there is no such page
}

const aboutPath = "/about"

// New returns the handler of the site. Pages are the same for everyone, so they
// are rendered here and not on each request.
func New(data *snapshot.Snapshot, version, site string) (http.Handler, error) {
	t, err := template.ParseFS(templates, "*.html")
	if err != nil {
		return nil, err
	}
	countries, err := buildFastest(data)
	if err != nil {
		return nil, err
	}
	var lead *fastest // the comparison of the most popular event
	for _, p := range countries {
		if lead == nil || p.event.ID == "333" && p.kind == snapshot.Average {
			lead = p
		}
	}
	uses, competitions := eventUses(data), competitionCounts(data)
	sections, err := buildSections(data, lead, uses, competitions)
	if err != nil {
		return nil, err
	}
	eventPages, err := buildEventPages(data, uses, countries)
	if err != nil {
		return nil, err
	}
	countryPages, err := buildCountryPages(data, uses, competitions)
	if err != nil {
		return nil, err
	}
	menu, level := buildMenu(data, sections, eventPages, countryPages)
	render := func(p page) ([]byte, error) {
		p.Version, p.Site, p.Menu, p.Level = version, site, menu, level
		p.ExportDate = data.ExportDate.UTC().Format("January 2, 2006")
		var buf bytes.Buffer
		err := t.ExecuteTemplate(&buf, "page.html", p)
		return buf.Bytes(), err
	}

	var highlights []highlight
	if level != nil {
		highlights = append(highlights, highlight{level.Path, level.Text, "See how many people are as fast as you in the 3x3x3"})
	}
	if lead != nil {
		highlights = append(highlights, highlight{lead.Path, "Fastest countries", "Compare the best people of each country, event by event"})
	}
	all := []page{{Title: "About", Canonical: aboutPath, Section: "About", About: true}}
	for path, h := range buildHomes(data, eventPages, highlights) {
		p := page{Title: "Speedcubing charts and analysis", path: path, Canonical: path, Home: h}
		if path != "/" {
			// The page of the event has the same charts and more.
			p.Canonical = h.More.Path
		}
		all = append(all, p)
	}
	for _, p := range countries {
		title := fmt.Sprintf("Fastest countries in %s, by %s", p.Event, kindName(p.kind))
		all = append(all, page{Title: title, Canonical: p.Path, Section: "Countries", Countries: p})
	}
	for _, s := range sections {
		switch s.Path {
		case "/events":
			s.Index = groupEvents(eventPages)
		case "/countries":
			s.Index = groupCountries(data, countryPages, 0)
		}
		for _, g := range s.Index {
			s.Pills = append(s.Pills, link{Path: "#" + g.ID, Text: g.Name})
		}
		all = append(all, page{Title: s.Heading, Canonical: s.Path, Section: s.Name, Charts: s})
	}
	for _, p := range eventPages {
		all = append(all, page{Title: p.Heading + " statistics", Canonical: p.Path, Section: p.Name, Charts: &p.section})
	}
	for _, p := range countryPages {
		all = append(all, page{Title: p.Heading + " speedcubing statistics", Canonical: p.Path, Section: p.Name, Charts: &p.section})
	}
	pages := make(map[string][]byte, len(all))
	for _, p := range all {
		if pages[cmp.Or(p.path, p.Canonical)], err = render(p); err != nil {
			return nil, err
		}
	}
	missing, err := render(page{Title: "Page not found"})
	if err != nil {
		return nil, err
	}
	// A page depends only on its address, the release and the data.
	etag := fmt.Sprintf(`"%s-%d"`, version, data.ExportDate.Unix())

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		body, ok := pages[r.URL.Path]
		if !ok {
			send(w, http.StatusNotFound, missing)
			return
		}
		w.Header().Set("ETag", etag)
		if strings.Contains(r.Header.Get("If-None-Match"), etag) {
			setCache(w.Header())
			w.WriteHeader(http.StatusNotModified)
			return
		}
		send(w, http.StatusOK, body)
	})
	mux.HandleFunc("GET /fonts/{name}", func(w http.ResponseWriter, r *http.Request) {
		body, err := fonts.ReadFile("fonts/" + r.PathValue("name"))
		if err != nil {
			send(w, http.StatusNotFound, missing)
			return
		}
		sendFile(w, "font/woff2", body)
	})
	mux.HandleFunc("GET /share-1.png", func(w http.ResponseWriter, r *http.Request) {
		sendFile(w, "image/png", shareImage)
	})
	// cmd/deploy compares this body with the version it has just installed.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(version))
	})
	return mux, nil
}

func send(w http.ResponseWriter, status int, body []byte) {
	setCache(w.Header())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	w.Write(body)
}

func sendFile(w http.ResponseWriter, kind string, body []byte) {
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.Write(body)
}

// setCache makes browsers always revalidate. CloudFront keeps a page for a
// minute, and then may serve it once more while it gets the new one, so data
// and releases show up without invalidations.
func setCache(h http.Header) {
	h.Set("Cache-Control", "public, max-age=0, s-maxage=60, stale-while-revalidate=600")
}
