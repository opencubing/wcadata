package web

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"embed"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/mail"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

//go:embed page.html header.html home.html countries.html section.html about.html legal.html chart-tools.html profile.html search.html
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

//go:embed icons/brand-2.svg icons/brand-3.svg icons/icon-1.png icons/touch-1.png
var brand embed.FS

//go:embed icons/favicon.ico
var favicon []byte

//go:embed chart-tools-4.js chart-tools-5.js chart-tools-6.js chart-tools-7.js chart-tools-8.js chart-image-3.js chart-image-4.js chart-image-5.js chart-range-1.js chart-range-2.js menu-1.js menu-5.js menu-6.js profile-1.js profile-2.js profile-3.js search-2.js tips-1.js tips-2.js
var scripts embed.FS

type page struct {
	Title       string
	Description string
	Version     string
	Canonical   string // path, empty when the page does not exist
	Site        string
	Language    string
	Languages   []languageLink
	NoIndex     bool
	ExportDate  string
	Home        *home
	Countries   *fastest
	Charts      *section
	Profile     *profileView
	About       bool
	Legal       string
	Shared      *chart // the one that the link is about, if any
	Share       shareTags
	Operator    Operator

	Section string
	Parent  *link
	Menu    []menuItem
	Level   *link
	Footer  []group

	metadata func(locale) (string, string)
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
	locales, err := loadLocales()
	if err != nil {
		return nil, err
	}
	renderers := make(map[string]*template.Template, len(locales))
	for _, l := range locales {
		if l.Tag != "en" {
			for _, country := range data.Countries {
				if name := l.region(country.ISO2, country.Name); name != country.Name {
					l.Messages[country.Name] = name
				}
			}
		}
		t, err := l.templates()
		if err != nil {
			return nil, fmt.Errorf("parse %s templates: %w", l.Tag, err)
		}
		renderers[l.Tag] = t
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
	if err := addFindings(sections, data, byCompetition); err != nil {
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
	continentPages, err := buildContinentPages(data, uses, competitions, sizes)
	if err != nil {
		return nil, err
	}
	linkContinents(data, continentPages, countryPages, sections)
	for _, p := range eventPages {
		p.nameCharts()
	}
	for _, p := range countryPages {
		p.nameCharts()
	}
	for _, p := range continentPages {
		p.nameCharts()
	}
	menu, level := buildMenu(sections, eventPages, countryPages, continentPages)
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
	for i := range menu {
		if menu[i].Path == "/people" {
			menu[i].Profiles = profiles.menuPeople()
		}
	}
	profiles.roster = newCompetitionRoster(data, byCompetition, sizes)
	compare := slices.ContainsFunc(sections, func(s *section) bool { return s.Path == comparePath })
	exportDate := data.ExportDate.UTC().Format("2006-01-02")
	// tagsOf needs the title and the address in the language of the page.
	tagsOf := func(p page, l locale) shareTags {
		tags := shareTags{Title: p.Title, Description: p.Description, URL: site + p.Canonical,
			Image: site + "/share-2.png", Alt: l.text("A chart made of cube stickers: how many people have each 3x3x3 average.")}
		if p.Shared != nil {
			return tags.pictured(l, site, p.Shared.CSVPath, exportDate, p.Shared).about(l, p.Shared)
		}
		if c := p.leadChart(); c != nil {
			return tags.pictured(l, site, c.CSVPath, exportDate, c)
		}
		return tags
	}
	fillPage := func(p page, l locale) page {
		p.Version, p.Site, p.Menu, p.Level, p.Footer = version, site, menu, level, footer
		p.Language, p.Languages = l.Tag, languageLinks(locales, p.Canonical)
		p.Parent = parentOf(p)
		p.Canonical = l.href(p.Canonical)
		p.Title, p.Description = l.text(p.Title), l.text(p.Description)
		p.ExportDate = l.date(data.ExportDate.UTC())
		p.Operator = operator
		p.Share = tagsOf(p, l)
		return p
	}
	renderPage := func(p page, l locale) ([]byte, error) {
		var buf bytes.Buffer
		err := renderers[l.Tag].ExecuteTemplate(&buf, "page.html", fillPage(p, l))
		return buf.Bytes(), err
	}
	render := func(p page) ([]byte, error) { return renderPage(p, locales[0]) }
	painter, err := newSharePainter(site)
	if err != nil {
		return nil, fmt.Errorf("prepare chart images: %w", err)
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
		metadata := func(l locale) (string, string) {
			if h.Year != 0 {
				return l.text("%d speedcubing statistics", h.Year), h.summary(l)
			}
			return l.text("Speedcubing statistics and charts"), h.summary(l)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: address, Home: h, metadata: metadata})
	}
	for _, p := range countries {
		p.Scatter = countryScatter(data, p, nil)
		metadata := func(l locale) (string, string) {
			name, kind := l.eventInSentence(p.event), l.text(kindName(p.kind))
			return l.text("Fastest countries in %s, by %s", name, kind),
				l.text("Compare countries in %s using the median of their top %d competitors' best %s results, not just the fastest person.", name, p.group, kind)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: "Countries", Countries: p, metadata: metadata})
	}
	for _, s := range sections {
		switch s.Path {
		case "/events":
			s.Index = groupEvents(eventPages)
		case "/countries":
			s.Index = groupCountries(data, countryPages)
		}
		if len(s.Pills) == 0 {
			for _, g := range s.Index {
				s.Pills = append(s.Pills, link{Path: "#" + g.ID, Text: g.Name})
			}
		}
		all = append(all, page{Title: s.Heading, Description: s.Intro, Canonical: s.Path, Section: s.Name, Charts: s})
	}
	for _, p := range eventPages {
		metadata := func(l locale) (string, string) {
			if p.event.ID == "333" && p.distributions != nil && p.distributions.kind == snapshot.Average {
				return l.text("3x3 speedcubing statistics: times and percentiles"),
					l.text("See how 3x3 speedcubing times are distributed in official WCA competitions, how rare a sub-10 average is, and how participation has changed.")
			}
			name := l.text(p.event.Name)
			return l.text("%s statistics", name),
				l.text("Explore %s competition results, participation and valid attempt counts from the official WCA export.", name)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: p.Name, Charts: &p.section, metadata: metadata})
	}
	for _, p := range countryPages {
		metadata := func(l locale) (string, string) {
			name := l.region(p.Icon, p.Heading)
			return l.text("%s speedcubing statistics", name),
				l.text("Explore speedcubing in %s: see who competes, which events they enter and how participation changes, using official WCA results.", name)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: p.Name, Charts: &p.section, metadata: metadata})
	}
	for _, p := range continentPages {
		metadata := func(l locale) (string, string) {
			name := l.text(p.Heading)
			return l.text("%s speedcubing statistics", name),
				l.text("%s: the fastest speedcubers, the competitors of each country and the best result in every event, from official WCA results.", name)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: p.Name, Charts: &p.section, metadata: metadata})
	}
	for _, l := range locales[1:] {
		if l.pages["/countries/*"] {
			for _, p := range all {
				if strings.HasPrefix(p.Canonical, "/countries/") {
					l.pages[p.Canonical] = true
				}
			}
		}
		for address := range l.pages {
			if !slices.ContainsFunc(all, func(p page) bool { return p.Canonical == address }) {
				delete(l.pages, address)
			}
		}
	}
	paths := map[string]string{}
	for _, p := range eventPages {
		paths[p.Icon] = p.Path
	}
	for _, p := range countryPages {
		paths[p.Icon] = p.Path
	}
	pages := make(map[string]staticPage, len(all))
	pageCompressor, err := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
	if err != nil {
		return nil, fmt.Errorf("initialize page compressor: %w", err)
	}
	csvFiles := make(map[string][]byte)
	csvByChart := make(map[*chart][]byte)
	distributions := make(map[string]*timeDistributions)
	for _, p := range eventPages {
		if p.distributions != nil {
			distributions[p.event.ID] = p.distributions
			for _, l := range locales {
				if l.Tag == "en" || l.pages[p.Path] {
					if err := p.distributions.addCSV(csvFiles, l); err != nil {
						return nil, fmt.Errorf("export %s time distributions for %s: %w", l.Tag, p.event.ID, err)
					}
				}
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
		body, err := render(p)
		if err != nil {
			return nil, err
		}
		hasData := !p.About && p.Legal == ""
		english, err := compressPage(pageCompressor, body, "en")
		if err != nil {
			return nil, fmt.Errorf("compress %s: %w", address, err)
		}
		english.hasData, english.address, english.share = hasData, address, fillPage(p, locales[0]).Share
		pages[address] = english
		for _, l := range locales[1:] {
			if l.pages[address] {
				target := l.href(address)
				local := p
				if p.Home != nil {
					if local.Home, err = l.localizeHome(p.Home, paths, csvFiles); err != nil {
						return nil, fmt.Errorf("localize %s: %w", target, err)
					}
				}
				if p.Charts != nil {
					if local.Charts, err = l.localizeSection(p.Charts, paths, csvFiles); err != nil {
						return nil, fmt.Errorf("localize %s: %w", target, err)
					}
					if p.Charts.introduction != nil {
						local.Title, local.Description = local.Charts.Heading, local.Charts.Intro
					}
				}
				if p.Countries != nil {
					charts, err := l.localizeCharts(p.charts(), paths, csvFiles)
					if err != nil {
						return nil, fmt.Errorf("localize %s: %w", target, err)
					}
					view := *p.Countries
					view.Chart = charts[0]
					if len(charts) > 1 {
						view.Scatter = charts[1]
					}
					local.Countries = &view
				}
				if p.metadata != nil {
					local.Title, local.Description = p.metadata(l)
				}
				body, err := renderPage(local, l)
				if err != nil {
					return nil, fmt.Errorf("render %s: %w", target, err)
				}
				translated, err := compressPage(pageCompressor, body, l.Tag)
				if err != nil {
					return nil, fmt.Errorf("compress %s: %w", target, err)
				}
				translated.hasData, translated.address, translated.share = hasData, address, fillPage(local, l).Share
				pages[target] = translated
			}
		}
	}
	missing, err := render(page{Title: "Page not found"})
	if err != nil {
		return nil, err
	}
	missingByLocale := make(map[string][]byte)
	for _, l := range locales[1:] {
		if len(l.pages) == 0 {
			continue
		}
		body, err := renderPage(page{Title: "Page not found"}, l)
		if err != nil {
			return nil, err
		}
		missingByLocale[strings.ToLower(l.Tag)] = body
	}
	// A page depends only on its address, the release and the data.
	etag := fmt.Sprintf(`"%s-%d"`, version, data.ExportDate.Unix())
	if body, ok := csvFiles[chartDataPrefix+"level/333/compare.csv"]; ok {
		csvFiles[chartDataPrefix+"level/compare.csv"] = body
	}
	// Several paths can share one chart's file: compress each file once.
	compressedCSV := make(map[string][]byte, len(csvFiles))
	compressedBody := make(map[*byte][]byte)
	for address, body := range csvFiles {
		compressed, ok := compressedBody[&body[0]]
		if !ok {
			if compressed, err = compress(pageCompressor, body); err != nil {
				return nil, fmt.Errorf("compress %s: %w", address, err)
			}
			compressedBody[&body[0]] = compressed
		}
		compressedCSV[address] = compressed
	}
	csvFiles = nil

	mux := http.NewServeMux()
	if err := addSearchRoutes(mux, pages, site, etag, data.ExportDate); err != nil {
		return nil, err
	}
	if err := addSearchIndexes(mux, all, data.Events, locales, etag); err != nil {
		return nil, err
	}
	charts := pageCharts(all)
	addShareImages(mux, painter, charts, locales, etag, func(l locale) string { return l.date(data.ExportDate.UTC()) })
	search := newPersonSearch(data, competitions)
	mux.Handle("POST "+searchPeoplePath, search)
	for _, l := range locales {
		if l.Tag == "en" || l.pages[levelPath] {
			addProfileRoutes(mux, profiles, search, func(p page) ([]byte, error) {
				return renderPage(p, l)
			}, l, l.etag(etag), compare, exportDate, func(w http.ResponseWriter, r *http.Request, c *chart) {
				painter.serve(w, r, c, l, l.etag(etag), l.date(data.ExportDate.UTC()))
			})
		}
		if l.Tag == "en" || len(l.pages) > 0 {
			mux.Handle("GET "+l.csvPath(chartDataPrefix), chartData(compressedCSV, l.etag(etag), exportDate, l))
			prefix := chartRangePrefix
			if l.Tag != "en" {
				prefix += strings.ToLower(l.Tag) + "/"
			}
			mux.Handle("GET "+prefix+"{event}/{period}", serveTimeDistributions(renderers[l.Tag], distributions, l.etag(etag), l))
		}
	}
	for _, event := range eventPages {
		if event.event.ID != "333" && slices.Contains(featuredEvents, event.event.ID) {
			mux.Handle("GET /"+event.event.ID, http.RedirectHandler(event.Path, http.StatusMovedPermanently))
		}
	}
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		body, ok := pages[r.URL.Path]
		if !ok {
			address, slash := strings.CutSuffix(r.URL.Path, "/")
			switch {
			case slash && pages[address].body != nil:
			case !slash && strings.Count(address, "/") == 1 && pages[address+"/"].language != "":
				address += "/"
			default:
				address = ""
			}
			if address != "" {
				target := *r.URL
				target.Path, target.RawPath = address, ""
				http.Redirect(w, r, target.RequestURI(), http.StatusMovedPermanently)
				return
			}
			prefix, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
			if missing := missingByLocale[prefix]; missing != nil {
				for _, l := range locales[1:] {
					if strings.EqualFold(l.Tag, prefix) {
						w.Header().Set("Content-Language", l.Tag)
						break
					}
				}
				send(w, http.StatusNotFound, missing)
				return
			}
			send(w, http.StatusNotFound, missing)
			return
		}
		if !r.URL.Query().Has(chartParameter) {
			body.serve(w, r, etag)
			return
		}
		id := r.URL.Query().Get(chartParameter)
		c := charts[path.Join(chartDataPrefix, body.address, id+".csv")]
		if c == nil || id != c.ID {
			// An old link still opens its page. The browser keeps what comes after the #.
			http.Redirect(w, r, r.URL.Path, http.StatusFound)
			return
		}
		l := locales[slices.IndexFunc(locales, func(l locale) bool { return l.Tag == body.language })]
		if l.Tag != "en" {
			c = l.localizeChart(c)
		}
		csvPath := l.csvPath(path.Join(chartDataPrefix, body.address, id+".csv"))
		shared, err := body.withTags(renderers[l.Tag], body.share.pictured(l, site, csvPath, exportDate, c).about(l, c))
		if err != nil {
			log.Printf("share %s: %v", r.URL.Path, err)
			body.serve(w, r, etag)
			return
		}
		shared.serve(w, r, strings.TrimSuffix(etag, `"`)+"-"+id+`"`)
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
	for _, name := range []string{"brand-2.svg", "brand-3.svg", "icon-1.png", "touch-1.png"} {
		body, err := brand.ReadFile("icons/" + name)
		if err != nil {
			return nil, err
		}
		kind := "image/svg+xml"
		if path.Ext(name) == ".png" {
			kind = "image/png"
		}
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			sendFile(w, kind, body)
		})
	}
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		// Browsers ask for this exact name, so a changed file cannot get a new one.
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Header().Set("Content-Type", "image/x-icon")
		w.Write(favicon)
	})
	mux.HandleFunc("GET /icons-7.svg", func(w http.ResponseWriter, r *http.Request) {
		sendFile(w, "image/svg+xml", icons)
	})
	for _, name := range []string{"chart-tools-4.js", "chart-tools-5.js", "chart-tools-6.js", "chart-tools-7.js", "chart-tools-8.js", "chart-image-3.js", "chart-image-4.js", "chart-image-5.js", "chart-range-1.js", "chart-range-2.js", "menu-1.js", "menu-5.js", "menu-6.js", "profile-1.js", "profile-2.js", "profile-3.js", "search-2.js", "tips-1.js", "tips-2.js"} {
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
		h.Set("Strict-Transport-Security", "max-age=31536000")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' https://static.cloudflareinsights.com; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://avatars.worldcubeassociation.org; connect-src 'self' https://www.worldcubeassociation.org https://cloudflareinsights.com; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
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
				// An event or a country without a page has no link to take the focus.
				b.Focus = b.Path == ""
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

// The CDN may serve a page once more after its minute, while it gets the new one.
func setCache(h http.Header) {
	h.Set("Cache-Control", "public, max-age=0, s-maxage=60, stale-while-revalidate=600")
}
