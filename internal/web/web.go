package web

import (
	"bytes"
	"cmp"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

//go:embed page.html home.html countries.html section.html about.html legal.html
var templates embed.FS

// Browsers keep fonts for good: a changed file needs a new name.
//
//go:embed fonts/*.woff2
var fonts embed.FS

// Other sites keep a copy of the image: a changed file needs a new name.
//
//go:embed share-1.png share-2.png
var shareImages embed.FS

// Browsers keep the icons for good: a changed file needs a new name.
//
//go:embed icons/icons-7.svg
var icons []byte

//go:embed icons/brand-2.svg
var brand []byte

//go:embed tips-1.js
var tips []byte

type page struct {
	Title      string
	Version    string
	Canonical  string // empty when the page does not exist
	Site       string
	path       string // if it is not the canonical one
	ExportDate string
	Home       *home
	Countries  *fastest
	Charts     *section
	About      bool
	Legal      string

	Section string
	Menu    []menuItem
	Level   *link
	Footer  []group
}

const aboutPath = "/about"

func New(data *snapshot.Snapshot, version, site string) (http.Handler, error) {
	t, err := template.ParseFS(templates, "*.html")
	if err != nil {
		return nil, err
	}
	countries, err := buildFastest(data)
	if err != nil {
		return nil, err
	}
	var lead *fastest
	if len(countries) > 0 {
		lead = countries[0]
	}
	if cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" }); cube >= 0 {
		kind, err := usualKind(data, cube)
		if err != nil {
			return nil, err
		}
		if f := fastestFor(countries, "333", kind); f != nil {
			lead = f
		}
	}
	uses := eventUses(data)
	competitions, sizes := competitionAttendance(data)
	sections, err := buildSections(data, lead, uses, competitions, sizes)
	if err != nil {
		return nil, err
	}
	eventPages, err := buildEventPages(data, uses, countries)
	if err != nil {
		return nil, err
	}
	countryPages, err := buildCountryPages(data, uses, competitions, sizes)
	if err != nil {
		return nil, err
	}
	menu, level := buildMenu(data, sections, eventPages, countryPages)
	extraLevels, err := moreLevelPages(data, sections, eventPages)
	if err != nil {
		return nil, err
	}
	sections = append(sections, extraLevels...)
	footer := buildFooter(menu, eventPages)
	render := func(p page) ([]byte, error) {
		p.Version, p.Site, p.Menu, p.Level, p.Footer = version, site, menu, level, footer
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
	all := []page{
		{Title: "About", Canonical: aboutPath, Section: "About", About: true},
		{Title: "Terms of use", Canonical: "/terms-of-use", Section: "About", Legal: "terms"},
		{Title: "Data sources", Canonical: "/data-sources", Section: "About", Legal: "data"},
		{Title: "Privacy policy", Canonical: "/privacy-policy", Section: "About", Legal: "privacy"},
	}
	homes := buildHomes(data, eventPages, highlights)
	for path, h := range homes {
		p := page{Title: "Speedcubing charts and analysis", path: path, Canonical: path, Home: h}
		if path != "/" {
			// The page of the event has the same charts and more.
			p.Canonical = h.More.Path
		}
		all = append(all, p)
	}
	for _, p := range countries {
		p.Scatter = countryScatter(data, p)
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
	paths := map[string]string{}
	for _, p := range eventPages {
		paths[p.Icon] = p.Path
	}
	for _, p := range countryPages {
		paths[p.Icon] = p.Path
	}
	pages := make(map[string][]byte, len(all))
	for _, p := range all {
		p.linkBars(paths)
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
	for _, name := range []string{"share-1.png", "share-2.png"} {
		body, err := shareImages.ReadFile(name)
		if err != nil {
			return nil, err
		}
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			sendFile(w, "image/png", body)
		})
	}
	mux.HandleFunc("GET /brand-2.svg", func(w http.ResponseWriter, r *http.Request) {
		sendFile(w, "image/svg+xml", brand)
	})
	mux.HandleFunc("GET /icons-7.svg", func(w http.ResponseWriter, r *http.Request) {
		sendFile(w, "image/svg+xml", icons)
	})
	mux.HandleFunc("GET /tips-1.js", func(w http.ResponseWriter, r *http.Request) {
		sendFile(w, "text/javascript; charset=utf-8", tips)
	})
	// cmd/deploy compares this body with the version it has just installed.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(version))
	})
	return mux, nil
}

func (p page) linkBars(paths map[string]string) {
	var charts []*chart
	if p.Home != nil {
		charts = append(charts, p.Home.Analysis...)
	}
	if p.Countries != nil {
		charts = append(charts, present(p.Countries.Chart, p.Countries.Scatter)...)
	}
	if p.Charts != nil {
		charts = append(charts, p.Charts.Charts...)
	}
	for _, c := range charts {
		for i := range c.Dots {
			if d := &c.Dots[i]; d.Path == "" && d.Icon != "" {
				d.Path = paths[d.Icon]
			}
		}
		for i := range c.Bands {
			if b := &c.Bands[i]; b.Path == "" {
				key := cmp.Or(b.Icon, b.LinkIcon)
				if key != "" {
					b.Path = paths[key]
				}
			}
		}
	}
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

// CloudFront may serve a page once more after its minute, while it gets the new one.
func setCache(h http.Header) {
	h.Set("Cache-Control", "public, max-age=0, s-maxage=60, stale-while-revalidate=600")
}
