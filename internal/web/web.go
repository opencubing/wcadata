package web

import (
	"bytes"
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

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/sharecard"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

//go:embed templates/*.html
var templates embed.FS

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
	Home        *analysis.Home
	Countries   *analysis.Fastest
	Charts      *analysis.Section
	Profile     *analysis.ProfileView
	About       bool
	Legal       string
	Shared      *chart.Chart // the one that the link is about, if any
	Share       shareTags
	Operator    Operator

	Section string
	Parent  *analysis.Link
	Menu    []menuItem
	Level   *analysis.Link
	Footer  []analysis.Group

	metadata func(locale.Locale) (string, string)
}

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
	locales, err := locale.Load()
	if err != nil {
		return nil, err
	}
	renderers := make(map[string]*template.Template, len(locales))
	for _, l := range locales {
		if l.Tag != "en" {
			for _, country := range data.Countries {
				if name := l.Region(country.ISO2, country.Name); name != country.Name {
					l.Messages[country.Name] = name
				}
			}
		}
		t, err := parseTemplates(l)
		if err != nil {
			return nil, fmt.Errorf("parse %s templates: %w", l.Tag, err)
		}
		renderers[l.Tag] = t
	}
	countries, err := analysis.BuildFastest(data)
	if err != nil {
		return nil, err
	}
	var lead *analysis.Fastest
	if len(countries) > 0 {
		lead = countries[0]
	}
	if cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" }); cube >= 0 {
		kind, err := analysis.UsualKind(data, cube)
		if err != nil {
			return nil, err
		}
		if f := analysis.FastestFor(countries, "333", kind); f != nil {
			lead = f
		}
	}
	uses := analysis.EventUses(data)
	byCompetition := analysis.ResultsByCompetition(data)
	competitions, sizes := analysis.CountAttendance(data, byCompetition)
	sections, err := analysis.BuildSections(data, lead, uses, competitions, sizes)
	if err != nil {
		return nil, err
	}
	if err := analysis.AddFindings(sections, data, byCompetition); err != nil {
		return nil, err
	}
	eventPages, err := analysis.BuildEventPages(data, uses, countries)
	if err != nil {
		return nil, err
	}
	countryPages, err := analysis.BuildCountryPages(data, uses, competitions, sizes)
	if err != nil {
		return nil, err
	}
	continentPages, err := analysis.BuildContinentPages(data, uses, competitions, sizes)
	if err != nil {
		return nil, err
	}
	analysis.LinkContinents(data, continentPages, countryPages, sections)
	for _, p := range eventPages {
		p.NameCharts()
	}
	for _, p := range countryPages {
		p.NameCharts()
	}
	for _, p := range continentPages {
		p.NameCharts()
	}
	menu, level := buildMenu(sections, eventPages, countryPages, continentPages)
	extraLevels, err := analysis.MoreLevelPages(data, sections, eventPages)
	if err != nil {
		return nil, err
	}
	sections = append(sections, extraLevels...)
	footer := buildFooter(menu, eventPages)
	profiles, err := analysis.NewProfileIndex(data)
	if err != nil {
		return nil, fmt.Errorf("build profile index: %w", err)
	}
	for i := range menu {
		if menu[i].Path == "/people" {
			menu[i].Profiles = profiles.MenuPeople()
		}
	}
	profiles.Roster = analysis.NewCompetitionRoster(data, byCompetition, sizes)
	compare := slices.ContainsFunc(sections, func(s *analysis.Section) bool { return s.Path == analysis.ComparePath })
	exportDate := data.ExportDate.UTC().Format("2006-01-02")
	// tagsOf needs the title and the address in the language of the page.
	tagsOf := func(p page, l locale.Locale) shareTags {
		tags := shareTags{Title: p.Title, Description: p.Description, URL: site + p.Canonical,
			Image: site + "/share-2.png", Alt: l.Text("A chart made of cube stickers: how many people have each 3x3x3 average.")}
		if p.Shared != nil {
			return tags.pictured(l, site, p.Shared.CSVPath, exportDate, p.Shared).about(l, p.Shared)
		}
		if c := p.leadChart(); c != nil {
			return tags.pictured(l, site, c.CSVPath, exportDate, c)
		}
		return tags
	}
	fillPage := func(p page, l locale.Locale) page {
		p.Version, p.Site, p.Menu, p.Level, p.Footer = version, site, menu, level, footer
		p.Language, p.Languages = l.Tag, languageLinks(locales, p.Canonical)
		p.Parent = parentOf(p)
		p.Canonical = href(l, p.Canonical)
		p.Title, p.Description = l.Text(p.Title), l.Text(p.Description)
		p.ExportDate = l.Date(data.ExportDate.UTC())
		p.Operator = operator
		p.Share = tagsOf(p, l)
		return p
	}
	renderPage := func(p page, l locale.Locale) ([]byte, error) {
		var buf bytes.Buffer
		err := renderers[l.Tag].ExecuteTemplate(&buf, "page.html", fillPage(p, l))
		return buf.Bytes(), err
	}
	render := func(p page) ([]byte, error) { return renderPage(p, locales[0]) }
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

	var highlights []analysis.Highlight
	for _, feature := range []struct {
		section, id, title, description string
	}{
		{"/people", "return-timing", "After the first competition", "See how the share of newcomers who return changes over the first 90 days."},
		{"/trends", "seasonality", "The competition calendar", "Find the busiest months in each continent."},
	} {
		for _, s := range sections {
			if s.Path == feature.section && slices.ContainsFunc(s.Charts, func(c *chart.Chart) bool { return c.ID == feature.id }) {
				highlights = append(highlights, analysis.Highlight{Path: s.Path + "#" + feature.id, Title: feature.title, Text: feature.description})
			}
		}
	}
	all := []page{
		{Title: analysis.ProfileName, Canonical: analysis.LevelPath, Description: "Look up a WCA ID to see how a competitor's results compare with the world and how their times have changed.", Section: analysis.ProfileName, Profile: &analysis.ProfileView{Examples: profiles.Examples(), Compare: compare}},
		{Title: "About", Canonical: analysis.AboutPath, Description: "Learn how WCA Analysis turns official speedcubing results into independent comparisons, distributions and trends.", Section: "About", About: true},
		{Title: "Terms of use", Canonical: "/terms-of-use", Description: "Read the terms for using and sharing charts and data from WCA Analysis.", Section: "About", Legal: "terms"},
		{Title: "Data sources", Canonical: "/data-sources", Description: "See which WCA results export powers the charts, what it contains, and how to credit the source.", Section: "About", Legal: "data"},
		{Title: "Privacy policy", Canonical: "/privacy-policy", Description: "See how WCA Analysis handles visitor and public competition data, and how to request a correction or removal.", Section: "About", Legal: "privacy"},
	}
	homes, err := analysis.BuildHomes(data, byCompetition, highlights)
	if err != nil {
		return nil, err
	}
	homes["/"].AddSectionCharts(sections)
	for address, h := range homes {
		metadata := func(l locale.Locale) (string, string) {
			if h.Year != 0 {
				return l.Text("%d speedcubing statistics", h.Year), h.Describe(l)
			}
			return l.Text("Speedcubing statistics and charts"), h.Describe(l)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: address, Home: h, metadata: metadata})
	}
	for _, p := range countries {
		p.Scatter = analysis.CountryScatter(data, p, nil)
		metadata := func(l locale.Locale) (string, string) {
			name, kind := analysis.EventInSentence(l, p.WCAEvent), l.Text(analysis.KindName(p.Kind))
			return l.Text("Fastest countries in %s, by %s", name, kind),
				l.Text("Compare countries in %s using the median of their top %d competitors' best %s results, not just the fastest person.", name, p.Group, kind)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: "Countries", Countries: p, metadata: metadata})
	}
	for _, s := range sections {
		switch s.Path {
		case "/events":
			s.Index = analysis.GroupEvents(eventPages)
		case "/countries":
			s.Index = analysis.GroupCountries(data, countryPages)
		}
		if len(s.Pills) == 0 {
			for _, g := range s.Index {
				s.Pills = append(s.Pills, analysis.Link{Path: "#" + g.ID, Text: g.Name})
			}
		}
		all = append(all, page{Title: s.Heading, Description: s.Intro, Canonical: s.Path, Section: s.Name, Charts: s})
	}
	for _, p := range eventPages {
		metadata := func(l locale.Locale) (string, string) {
			if p.Event.ID == "333" && p.Distributions != nil && p.Distributions.Kind == snapshot.Average {
				return l.Text("3x3 speedcubing statistics: times and percentiles"),
					l.Text("See how 3x3 speedcubing times are distributed in official WCA competitions, how rare a sub-10 average is, and how participation has changed.")
			}
			name := l.Text(p.Event.Name)
			return l.Text("%s statistics", name),
				l.Text("Explore %s competition results, participation and valid attempt counts from the official WCA export.", name)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: p.Name, Charts: &p.Section, metadata: metadata})
	}
	for _, p := range countryPages {
		metadata := func(l locale.Locale) (string, string) {
			name := l.Region(p.Icon, p.Heading)
			return l.Text("%s speedcubing statistics", name),
				l.Text("Explore speedcubing in %s: see who competes, which events they enter and how participation changes, using official WCA results.", name)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: p.Name, Charts: &p.Section, metadata: metadata})
	}
	for _, p := range continentPages {
		metadata := func(l locale.Locale) (string, string) {
			name := l.Text(p.Heading)
			return l.Text("%s speedcubing statistics", name),
				l.Text("%s: the fastest speedcubers, the competitors of each country and the best result in every event, from official WCA results.", name)
		}
		title, description := metadata(locales[0])
		all = append(all, page{Title: title, Description: description, Canonical: p.Path, Section: p.Name, Charts: &p.Section, metadata: metadata})
	}
	for _, l := range locales[1:] {
		if l.Translated["/countries/*"] {
			for _, p := range all {
				if strings.HasPrefix(p.Canonical, "/countries/") {
					l.Translated[p.Canonical] = true
				}
			}
		}
		for address := range l.Translated {
			if !slices.ContainsFunc(all, func(p page) bool { return p.Canonical == address }) {
				delete(l.Translated, address)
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
	csvByChart := make(map[*chart.Chart][]byte)
	distributions := make(map[string]*analysis.TimeDistributions)
	for _, p := range eventPages {
		if p.Distributions != nil {
			distributions[p.Event.ID] = p.Distributions
			for _, l := range locales {
				if l.Tag == "en" || l.Translated[p.Path] {
					if err := p.Distributions.AddCSV(csvFiles, l); err != nil {
						return nil, fmt.Errorf("export %s time distributions for %s: %w", l.Tag, p.Event.ID, err)
					}
				}
			}
		}
	}
	for _, p := range all {
		address := p.Canonical
		for _, c := range p.charts() {
			analysis.LinkBars(c, paths)
			c.CSVPath = path.Join(analysis.ChartDataPrefix, address, c.ID+".csv")
			body, ok := csvByChart[c]
			if !ok {
				body, err = chart.CSV(c)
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
			if l.Translated[address] {
				target := href(l, address)
				local := p
				if p.Home != nil {
					if local.Home, err = analysis.LocalizeHome(l, p.Home, paths, csvFiles); err != nil {
						return nil, fmt.Errorf("localize %s: %w", target, err)
					}
				}
				if p.Charts != nil {
					if local.Charts, err = analysis.LocalizeSection(l, p.Charts, paths, csvFiles); err != nil {
						return nil, fmt.Errorf("localize %s: %w", target, err)
					}
					if p.Charts.Introduction != nil {
						local.Title, local.Description = local.Charts.Heading, local.Charts.Intro
					}
				}
				if p.Countries != nil {
					charts, err := analysis.LocalizeCharts(l, p.charts(), paths, csvFiles)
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
		if len(l.Translated) == 0 {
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
	if body, ok := csvFiles[analysis.ChartDataPrefix+"level/333/compare.csv"]; ok {
		csvFiles[analysis.ChartDataPrefix+"level/compare.csv"] = body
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
	addShareImages(mux, painter, charts, locales, etag, func(l locale.Locale) string { return l.Date(data.ExportDate.UTC()) })
	search := newPersonSearch(data, competitions)
	mux.Handle("POST "+searchPeoplePath, search)
	for _, l := range locales {
		if l.Tag == "en" || l.Translated[analysis.LevelPath] {
			addProfileRoutes(mux, profiles, search, func(p page) ([]byte, error) {
				return renderPage(p, l)
			}, l, localETag(l, etag), compare, exportDate, func(w http.ResponseWriter, r *http.Request, c *chart.Chart) {
				serveShareImage(painter, w, r, c, l, localETag(l, etag), l.Date(data.ExportDate.UTC()))
			})
		}
		if l.Tag == "en" || len(l.Translated) > 0 {
			mux.Handle("GET "+analysis.CSVPath(l, analysis.ChartDataPrefix), chartData(compressedCSV, localETag(l, etag), exportDate, l))
			prefix := analysis.ChartRangePrefix
			if l.Tag != "en" {
				prefix += strings.ToLower(l.Tag) + "/"
			}
			mux.Handle("GET "+prefix+"{event}/{period}", serveTimeDistributions(renderers[l.Tag], distributions, localETag(l, etag), l))
		}
	}
	for _, event := range eventPages {
		if event.Event.ID != "333" && slices.Contains(analysis.FeaturedEvents, event.Event.ID) {
			mux.Handle("GET /"+event.Event.ID, http.RedirectHandler(event.Path, http.StatusMovedPermanently))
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
		c := charts[path.Join(analysis.ChartDataPrefix, body.address, id+".csv")]
		if c == nil || id != c.ID {
			// An old link still opens its page. The browser keeps what comes after the #.
			http.Redirect(w, r, r.URL.Path, http.StatusFound)
			return
		}
		l := locales[slices.IndexFunc(locales, func(l locale.Locale) bool { return l.Tag == body.language })]
		if l.Tag != "en" {
			c = chart.Localize(l, c)
		}
		csvPath := analysis.CSVPath(l, path.Join(analysis.ChartDataPrefix, body.address, id+".csv"))
		shared, err := body.withTags(renderers[l.Tag], body.share.pictured(l, site, csvPath, exportDate, c).about(l, c))
		if err != nil {
			log.Printf("share %s: %v", r.URL.Path, err)
			body.serve(w, r, etag)
			return
		}
		shared.serve(w, r, strings.TrimSuffix(etag, `"`)+"-"+id+`"`)
	})
	if err := addStaticRoutes(mux); err != nil {
		return nil, err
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

func (p page) charts() []*chart.Chart {
	switch {
	case p.Home != nil:
		charts := slices.Clone(p.Home.Cards)
		for _, topic := range p.Home.Analysis {
			charts = append(charts, topic.Charts...)
		}
		return charts
	case p.Countries != nil:
		return analysis.Present(p.Countries.Chart, p.Countries.Scatter)
	case p.Charts != nil:
		return slices.Concat(p.Charts.Cards, p.Charts.Charts)
	}
	return nil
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
