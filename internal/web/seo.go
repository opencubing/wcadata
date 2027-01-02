package web

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/analysis"
)

func siteOrigin(site string) (string, error) {
	site = strings.TrimSuffix(site, "/")
	u, err := url.Parse(site)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" ||
		u.User != nil || u.Path != "" || u.ForceQuery || u.RawQuery != "" || strings.Contains(site, "#") {
		return "", fmt.Errorf("public URL must be an HTTP or HTTPS origin, such as https://example.com")
	}
	return site, nil
}

// parentOf gives the overview page of an event or a country.
func parentOf(p page) *analysis.Link {
	overview := "/" + strings.ToLower(p.Section)
	if (p.Section == "Events" || p.Section == "Countries") && strings.HasPrefix(p.Canonical, overview+"/") {
		return &analysis.Link{Path: overview, Text: p.Section}
	}
	return nil
}

func addSearchRoutes(mux *http.ServeMux, pages map[string]staticPage, site, etag string, updated time.Time) error {
	type entry struct {
		Location string `xml:"loc"`
		Modified string `xml:"lastmod,omitempty"`
	}
	sitemap := struct {
		XMLName xml.Name `xml:"urlset"`
		XMLNS   string   `xml:"xmlns,attr"`
		URLs    []entry  `xml:"url"`
	}{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, address := range slices.Sorted(maps.Keys(pages)) {
		e := entry{Location: site + address}
		if pages[address].hasData {
			e.Modified = updated.UTC().Format(time.DateOnly)
		}
		sitemap.URLs = append(sitemap.URLs, e)
	}
	body, err := xml.MarshalIndent(sitemap, "", "  ")
	if err != nil {
		return fmt.Errorf("build sitemap: %w", err)
	}
	for _, asset := range []struct {
		name, kind string
		body       []byte
	}{
		{"sitemap.xml", "application/xml; charset=utf-8", append([]byte(xml.Header), body...)},
		{"robots.txt", "text/plain; charset=utf-8", []byte("User-agent: *\nAllow: /\nDisallow: " + analysis.ChartDataPrefix + "\nDisallow: " + analysis.ChartRangePrefix + "\nDisallow: " + searchPrefix + "\n\nSitemap: " + site + "/sitemap.xml\n")},
	} {
		mux.HandleFunc("GET /"+asset.name, func(w http.ResponseWriter, r *http.Request) {
			setCache(w.Header())
			w.Header().Set("Content-Type", asset.kind)
			w.Header().Set("ETag", etag)
			http.ServeContent(w, r, asset.name, time.Time{}, bytes.NewReader(asset.body))
		})
	}
	return nil
}
