// Package web renders the pages of the site from a snapshot.
package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

//go:embed page.html home.html countries.html section.html
var templates embed.FS

// page is what the templates show.
type page struct {
	Title      string
	Version    string
	Canonical  string // empty when the page does not exist
	ExportDate string
	Home       *home    // only on the front page
	Countries  *fastest // only on its pages
	Single     *section // only on pages with one chart

	Section string // text of the menu that is current
	Menu    []link
	Level   *link // the button, or nil if there is no such page
}

// New returns the handler of the site. Pages are the same for everyone, so they
// are rendered here and not on each request.
func New(data *snapshot.Snapshot, version string) (http.Handler, error) {
	t, err := template.ParseFS(templates, "*.html")
	if err != nil {
		return nil, err
	}
	countries, err := buildFastest(data)
	if err != nil {
		return nil, err
	}
	sections, err := buildSections(data)
	if err != nil {
		return nil, err
	}
	menu := []link{{Path: "/", Text: "Overview"}}
	if len(countries) > 0 {
		lead := countries[0] // the menu leads to the most popular event
		for _, p := range countries {
			if p.event.ID == "333" && p.kind == snapshot.Average {
				lead = p
			}
		}
		menu = append(menu, link{Path: lead.Path, Text: "Countries"})
	}
	var level *link
	for _, s := range sections {
		if l := (link{Path: s.Path, Text: s.Name}); s.Path == levelPath {
			level = &l
		} else {
			menu = append(menu, l)
		}
	}
	render := func(p page) ([]byte, error) {
		p.Version, p.Menu, p.Level = version, menu, level
		p.ExportDate = data.ExportDate.UTC().Format("January 2, 2006")
		var buf bytes.Buffer
		err := t.ExecuteTemplate(&buf, "page.html", p)
		return buf.Bytes(), err
	}
	h, err := buildHome(data)
	if err != nil {
		return nil, err
	}
	if level != nil {
		h.Highlights = append(h.Highlights, highlight{level.Path, level.Text, "See how many people are as fast as you in the 3x3x3"})
	}
	if len(countries) > 0 {
		h.Highlights = append(h.Highlights, highlight{menu[1].Path, "Fastest countries", "Compare the best people of each country, event by event"})
	}
	pages := map[string][]byte{}
	if pages["/"], err = render(page{Title: "Speedcubing charts and analysis", Canonical: "/", Section: "Overview", Home: h}); err != nil {
		return nil, err
	}
	for _, p := range countries {
		title := fmt.Sprintf("Fastest countries in %s, by %s", p.Event, kindName(p.kind))
		if pages[p.Path], err = render(page{Title: title, Canonical: p.Path, Section: "Countries", Countries: p}); err != nil {
			return nil, err
		}
	}
	for _, s := range sections {
		if pages[s.Path], err = render(page{Title: s.Chart.Title, Canonical: s.Path, Section: s.Name, Single: s}); err != nil {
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

// setCache makes browsers always revalidate. CloudFront keeps a page for a
// minute, and then may serve it once more while it gets the new one, so data
// and releases show up without invalidations.
func setCache(h http.Header) {
	h.Set("Cache-Control", "public, max-age=0, s-maxage=60, stale-while-revalidate=600")
}
