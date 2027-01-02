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
	c, err := buildContent(data)
	if err != nil {
		return nil, err
	}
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
		p.Version, p.Site, p.Menu, p.Level, p.Footer = version, site, c.menu, c.level, c.footer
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

	all := c.pages()
	keepTranslated(locales, all)
	paths := c.iconPaths()
	pages := make(map[string]staticPage, len(all))
	pageCompressor, err := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
	if err != nil {
		return nil, fmt.Errorf("initialize page compressor: %w", err)
	}
	csvFiles := make(map[string][]byte)
	csvByChart := make(map[*chart.Chart][]byte)
	distributions := make(map[string]*analysis.TimeDistributions)
	for _, p := range c.events {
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
	search := newPersonSearch(data, c.visits)
	mux.Handle("POST "+searchPeoplePath, search)
	for _, l := range locales {
		if l.Tag == "en" || l.Translated[analysis.LevelPath] {
			addProfileRoutes(mux, c.profiles, search, func(p page) ([]byte, error) {
				return renderPage(p, l)
			}, l, localETag(l, etag), c.canCompare(), exportDate, func(w http.ResponseWriter, r *http.Request, c *chart.Chart) {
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
	for _, event := range c.events {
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
