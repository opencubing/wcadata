package web

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestSearchDiscovery(t *testing.T) {
	const site = "https://example.com"
	h, err := New(rangeSnapshot(), "v1", site+"/")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://edge.example"+path, nil))
		return w
	}

	w := get("/robots.txt")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Sitemap: "+site+"/sitemap.xml") {
		t.Fatalf("robots.txt (HTTP %d): %s", w.Code, w.Body)
	}
	w = get("/sitemap.xml")
	var sitemap struct {
		XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
		URLs    []struct {
			Location string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(w.Body.Bytes(), &sitemap); err != nil || w.Code != 200 || w.Header().Get("Content-Type") != "application/xml; charset=utf-8" {
		t.Fatalf("sitemap.xml (HTTP %d): %v", w.Code, err)
	}
	seen := map[string]bool{}
	for _, u := range sitemap.URLs {
		path, ok := strings.CutPrefix(u.Location, site)
		if !ok || !strings.HasPrefix(path, "/") || seen[path] || strings.ContainsAny(path, "?#") {
			t.Fatalf("unexpected or repeated sitemap URL: %s", u.Location)
		}
		seen[path] = true
		w := get(path)
		if w.Code != 200 || w.Header().Get("X-Robots-Tag") != "" ||
			!strings.Contains(w.Body.String(), `<link rel="canonical" href="`+u.Location+`">`) {
			t.Errorf("sitemap URL is not an indexable canonical: %s", u.Location)
		}
	}
	for _, path := range []string{"/", "/events", "/events/333", "/countries/aland", "/years/2025", "/level"} {
		if !seen[path] {
			t.Errorf("sitemap is missing %s", path)
		}
	}
	for _, path := range []string{"/level/search", "/chart-range/333/all", "/chart-data/events/333/time-distribution.csv"} {
		w := get(path)
		if seen[path] || w.Code != 200 || w.Header().Get("X-Robots-Tag") != "noindex" {
			t.Errorf("utility URL should stay available and out of search: %s", path)
		}
	}
	if w := get("/events/?utm_source=example"); w.Code != 301 || w.Header().Get("Location") != "/events?utm_source=example" {
		t.Errorf("trailing slash: HTTP %d, Location %q", w.Code, w.Header().Get("Location"))
	}
	if w := get("/does-not-exist/"); w.Code != 404 {
		t.Errorf("unknown path: HTTP %d, want 404", w.Code)
	}
}

func TestSearchMetadata(t *testing.T) {
	const site = "https://example.com"
	h, err := New(rangeSnapshot(), "v1", site)
	if err != nil {
		t.Fatal(err)
	}
	schema := regexp.MustCompile(`(?s)<script type="application/ld\+json">\s*(.*?)</script>`)
	description := regexp.MustCompile(`<meta name="description" content="([^"]+)">`)
	seen := map[string]bool{}
	for _, path := range []string{"/", "/events/333", "/countries/aland", "/people", "/trends", "/years/2025", "/years/2026"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		body := w.Body.String()
		desc := description.FindStringSubmatch(body)
		if w.Code != 200 || desc == nil || seen[desc[1]] {
			t.Fatalf("%s: expected a distinct description (HTTP %d)", path, w.Code)
		}
		seen[desc[1]] = true
		data := schema.FindStringSubmatch(body)
		if path == "/" {
			var fields map[string]string
			if data == nil || json.Unmarshal([]byte(data[1]), &fields) != nil ||
				fields["@type"] != "WebSite" || fields["name"] != "WCA Analysis" || fields["url"] != site+"/" {
				t.Fatalf("invalid WebSite structured data: %q", data)
			}
		} else if data != nil {
			t.Errorf("%s: WebSite structured data should appear only on the homepage", path)
		}
		if path == "/years/2025" && (!strings.Contains(body, "<h1>2025 speedcubing statistics</h1>") ||
			!strings.Contains(desc[1], "180 competitors across 1 competition.")) {
			t.Errorf("annual page should describe its own results: %s", desc[1])
		}
	}
}
