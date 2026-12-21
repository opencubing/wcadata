package web

import (
	"bytes"
	"cmp"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"net/mail"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

//go:embed page.html header.html home.html countries.html section.html about.html legal.html chart-tools.html profile.html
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

//go:embed icons/brand-2.svg icons/brand-3.svg
var brand embed.FS

//go:embed tips-1.js
var tips []byte

//go:embed chart-tools-4.js chart-tools-5.js chart-tools-6.js chart-image-3.js chart-image-4.js chart-range-1.js menu-1.js menu-5.js profile-1.js profile-2.js profile-3.js
var scripts embed.FS

type page struct {
	Title       string
	Description string
	Version     string
	Canonical   string // path, empty when the page does not exist
	Site        string
	ExportDate  string
	Home        *home
	Countries   *fastest
	Charts      *section
	Profile     *profileView
	About       bool
	Legal       string
	Operator    Operator

	Section string
	Menu    []menuItem
	Level   *link
	Footer  []group
}

const aboutPath = "/about"

type Operator struct {
	Name         string
	PrivacyEmail string
	Country      string
}

func New(data *snapshot.Snapshot, version, site string) (http.Handler, error) {
	return NewWithOperator(data, version, site, Operator{})
}

func NewWithOperator(data *snapshot.Snapshot, version, site string, operator Operator) (http.Handler, error) {
	site, err := siteOrigin(site)
	if err != nil {
		return nil, err
	}
	if operator != (Operator{}) {
		address, err := mail.ParseAddress(operator.PrivacyEmail)
		if strings.TrimSpace(operator.Name) == "" || err != nil || address.Address != operator.PrivacyEmail || strings.ContainsAny(operator.PrivacyEmail, "?#%&") {
			return nil, fmt.Errorf("set the operator name and a plain privacy email address together")
		}
	}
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
	byCompetition := resultsByCompetition(data)
	competitions, sizes := countAttendance(data, byCompetition)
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
	menu, level := buildMenu(sections, eventPages, countryPages)
	extraLevels, err := moreLevelPages(data, sections, eventPages)
	if err != nil {
		return nil, err
	}
	sections = append(sections, extraLevels...)
	footer := buildFooter(menu, eventPages)
	profiles, err := newProfileIndex(data)
	if err != nil {
		return nil, fmt.Errorf("build profile index: %w", err)
	}
	profiles.roster = newCompetitionRoster(data, byCompetition, sizes)
	compare := slices.ContainsFunc(sections, func(s *section) bool { return s.Path == comparePath })
	render := func(p page) ([]byte, error) {
		p.Version, p.Site, p.Menu, p.Level, p.Footer = version, site, menu, level, footer
		p.ExportDate = data.ExportDate.UTC().Format("January 2, 2006")
		p.Operator = operator
		var buf bytes.Buffer
		err := t.ExecuteTemplate(&buf, "page.html", p)
		return buf.Bytes(), err
	}

	var highlights []highlight
	for _, feature := range []struct {
		section, id, title, description string
	}{
		{"/people", "return-timing", "After the first competition", "See how the share of newcomers who return changes over the first 90 days."},
		{"/trends", "seasonality", "The competition calendar", "Find the busiest months in each continent."},
	} {
		for _, s := range sections {
			if s.Path == feature.section && slices.ContainsFunc(s.Charts, func(c *chart) bool { return c.ID == feature.id }) {
				highlights = append(highlights, highlight{s.Path + "#" + feature.id, feature.title, feature.description})
			}
		}
	}
	all := []page{
		{Title: profileName, Canonical: levelPath, Description: "Look up a WCA ID to see how a competitor's results compare with the world and how their times have changed.", Section: profileName, Profile: &profileView{Examples: profiles.examples(), Compare: compare}},
		{Title: "About", Canonical: aboutPath, Description: "Learn how WCA Analysis turns official speedcubing results into independent comparisons, distributions and trends.", Section: "About", About: true},
		{Title: "Terms of use", Canonical: "/terms-of-use", Description: "Read the terms for using and sharing charts and data from WCA Analysis.", Section: "About", Legal: "terms"},
		{Title: "Data sources", Canonical: "/data-sources", Description: "See which WCA results export powers the charts, what it contains, and how to credit the source.", Section: "About", Legal: "data"},
		{Title: "Privacy policy", Canonical: "/privacy-policy", Description: "See how WCA Analysis handles visitor and public competition data, and how to request a correction or removal.", Section: "About", Legal: "privacy"},
	}
	homes, err := buildHomes(data, byCompetition, highlights)
	if err != nil {
		return nil, err
	}
	homes["/"].addSectionCharts(sections)
	for address, h := range homes {
		title := "Speedcubing statistics and charts"
		if h.Year != 0 {
			title = fmt.Sprintf("%d speedcubing statistics", h.Year)
		}
		all = append(all, page{Title: title, Description: h.Summary, Canonical: address, Home: h})
	}
	for _, p := range countries {
		p.Scatter = countryScatter(data, p, nil)
		title := fmt.Sprintf("Fastest countries in %s, by %s", p.Event, kindName(p.kind))
		description := fmt.Sprintf("Compare countries in %s using the median of their top %d competitors' best %s results, not just the fastest person.", p.Event, p.group, kindName(p.kind))
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: "Countries", Countries: p})
	}
	for _, s := range sections {
		switch s.Path {
		case "/events":
			s.Index = groupEvents(eventPages)
		case "/countries":
			s.Index = groupCountries(data, countryPages)
		}
		for _, g := range s.Index {
			s.Pills = append(s.Pills, link{Path: "#" + g.ID, Text: g.Name})
		}
		all = append(all, page{Title: s.Heading, Description: s.Intro, Canonical: s.Path, Section: s.Name, Charts: s})
	}
	for _, p := range eventPages {
		title := p.Heading + " statistics"
		description := fmt.Sprintf("Explore %s competition results, participation and valid attempt counts from the official WCA export.", p.event.Name)
		if p.event.ID == "333" && p.distributions != nil && p.distributions.kind == snapshot.Average {
			title = "3x3 speedcubing statistics: times and percentiles"
			description = "See how 3x3 speedcubing times are distributed in official WCA competitions, how rare a sub-10 average is, and how participation has changed."
		}
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: p.Name, Charts: &p.section})
	}
	for _, p := range countryPages {
		title := p.Heading + " speedcubing statistics"
		description := fmt.Sprintf("Explore speedcubing in %s: see who competes, which events they enter and how participation changes, using official WCA results.", p.Heading)
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: p.Name, Charts: &p.section})
	}
	paths := map[string]string{}
	for _, p := range eventPages {
		paths[p.Icon] = p.Path
	}
	for _, p := range countryPages {
		paths[p.Icon] = p.Path
	}
	pages := make(map[string][]byte, len(all))
	csvFiles := make(map[string][]byte)
	csvByChart := make(map[*chart][]byte)
	distributions := make(map[string]*timeDistributions)
	for _, p := range eventPages {
		if p.distributions != nil {
			distributions[p.event.ID] = p.distributions
			if err := p.distributions.addCSV(csvFiles); err != nil {
				return nil, fmt.Errorf("export time distributions for %s: %w", p.event.ID, err)
			}
		}
	}
	for _, p := range all {
		address := p.Canonical
		for _, c := range p.charts() {
			c.linkBars(paths)
			c.CSVPath = path.Join(chartDataPrefix, address, c.ID+".csv")
			body, ok := csvByChart[c]
			if !ok {
				body, err = chartCSV(c)
				if err != nil {
					return nil, fmt.Errorf("export chart %s: %w", c.CSVPath, err)
				}
				csvByChart[c] = body
			}
			csvFiles[c.CSVPath] = body
		}
		if pages[address], err = render(p); err != nil {
			return nil, err
		}
	}
	missing, err := render(page{Title: "Page not found"})
	if err != nil {
		return nil, err
	}
	// A page depends only on its address, the release and the data.
	etag := fmt.Sprintf(`"%s-%d"`, version, data.ExportDate.Unix())
	if body, ok := csvFiles[chartDataPrefix+"level/333/compare.csv"]; ok {
		csvFiles[chartDataPrefix+"level/compare.csv"] = body
	}

	mux := http.NewServeMux()
	if err := addSearchRoutes(mux, pages, site, etag); err != nil {
		return nil, err
	}
	exportDate := data.ExportDate.UTC().Format("2006-01-02")
	addProfileRoutes(mux, profiles, render, etag, compare, exportDate)
	mux.Handle("GET "+chartDataPrefix, chartData(csvFiles, etag, exportDate))
	mux.Handle("GET /chart-range/{event}/{period}", serveTimeDistributions(t, distributions, etag))
	for _, event := range eventPages {
		if event.event.ID != "333" && slices.Contains(featuredEvents, event.event.ID) {
			mux.Handle("GET /"+event.event.ID, http.RedirectHandler(event.Path, http.StatusMovedPermanently))
		}
	}
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		body, ok := pages[r.URL.Path]
		if !ok {
			if address, slash := strings.CutSuffix(r.URL.Path, "/"); slash && pages[address] != nil {
				target := *r.URL
				target.Path, target.RawPath = address, ""
				http.Redirect(w, r, target.RequestURI(), http.StatusMovedPermanently)
				return
			}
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
	for _, name := range []string{"brand-2.svg", "brand-3.svg"} {
		body, err := brand.ReadFile("icons/" + name)
		if err != nil {
			return nil, err
		}
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			sendFile(w, "image/svg+xml", body)
		})
	}
	mux.HandleFunc("GET /icons-7.svg", func(w http.ResponseWriter, r *http.Request) {
		sendFile(w, "image/svg+xml", icons)
	})
	mux.HandleFunc("GET /tips-1.js", func(w http.ResponseWriter, r *http.Request) {
		sendFile(w, "text/javascript; charset=utf-8", tips)
	})
	for _, name := range []string{"chart-tools-4.js", "chart-tools-5.js", "chart-tools-6.js", "chart-image-3.js", "chart-image-4.js", "chart-range-1.js", "menu-1.js", "menu-5.js", "profile-1.js", "profile-2.js", "profile-3.js"} {
		body, err := scripts.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("read script: %w", err)
		}
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			sendFile(w, "text/javascript; charset=utf-8", body)
		})
	}
	// cmd/deploy compares this body with the version it has just installed.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(version))
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://avatars.worldcubeassociation.org; connect-src 'self' https://www.worldcubeassociation.org; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		mux.ServeHTTP(w, r)
	}), nil
}

func (p page) charts() []*chart {
	switch {
	case p.Home != nil:
		charts := slices.Clone(p.Home.Cards)
		for _, topic := range p.Home.Analysis {
			charts = append(charts, topic.Charts...)
		}
		return charts
	case p.Countries != nil:
		return present(p.Countries.Chart, p.Countries.Scatter)
	case p.Charts != nil:
		return slices.Concat(p.Charts.Cards, p.Charts.Charts)
	}
	return nil
}

func (c *chart) linkBars(paths map[string]string) {
	for i := range c.Bands {
		if b := &c.Bands[i]; b.Path == "" {
			if key := cmp.Or(b.Icon, b.LinkIcon); key != "" {
				b.Path = paths[key]
			}
		}
	}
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
