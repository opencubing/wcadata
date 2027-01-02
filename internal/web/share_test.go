package web

import (
	"html"
	"image/png"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/sharecard"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func metaTag(t *testing.T, body, property string) string {
	t.Helper()
	found := regexp.MustCompile(`<meta property="`+property+`" content="([^"]*)">`).FindAllStringSubmatch(body, -1)
	if len(found) != 1 {
		t.Fatalf("%d tags %s, want one", len(found), property)
	}
	return html.UnescapeString(found[0][1])
}

func TestLinkToChart(t *testing.T) {
	h, err := New(snapshottest.Small(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	for _, prefix := range []string{"", "/es", "/ja"} {
		page := get(prefix + "/events")
		ids := regexp.MustCompile(`class="card[^"]*" id="([^"]+)"|id="([^"]+)" class="card`).FindAllStringSubmatch(page.Body.String(), -1)
		if len(ids) == 0 {
			t.Fatalf("%s/events has no charts", prefix)
		}
		for _, id := range ids {
			address := prefix + "/events?chart=" + id[1] + id[2]
			shared := get(address)
			body := shared.Body.String()
			if shared.Code != 200 || shared.Header().Get("ETag") == page.Header().Get("ETag") {
				t.Fatalf("%s: status %d, ETag %s", address, shared.Code, shared.Header().Get("ETag"))
			}
			if got := metaTag(t, body, "og:url"); got != "https://example.com"+address {
				t.Errorf("%s: og:url %s", address, got)
			}
			if !strings.Contains(body, `<link rel="canonical" href="https://example.com`+prefix+`/events">`) {
				t.Errorf("%s: the canonical must stay on the page", address)
			}
			checkImage(t, get, metaTag(t, body, "og:image"))
		}
	}
	for path, want := range map[string]int{
		"/events?chart=unknown": 302, "/events?chart=../people": 302,
		"/chart-image/events/unknown.png": 404, "/chart-image/events/popular.csv": 404, "/chart-image/": 404,
	} {
		if w := get(path); w.Code != want {
			t.Errorf("%s: status %d, want %d", path, w.Code, want)
		}
	}
}

func TestLinkToProfileChart(t *testing.T) {
	data := snapshottest.Build(2, []uint32{20200103, 20210116, 20220309}, []snapshottest.Result{
		{Event: 0, Competition: 0, Person: 0, Single: 900, Average: 1000, Flags: 0}, {Event: 0, Competition: 0, Person: 1, Single: 1100, Average: 1250, Flags: 0},
		{Event: 0, Competition: 1, Person: 0, Single: 800, Average: 950, Flags: 0}, {Event: 0, Competition: 2, Person: 0, Single: 700, Average: 900, Flags: 0},
	})
	data.PersonID = []snapshot.PersonID{snapshot.PersonID([]byte("2020TEST01")), snapshot.PersonID([]byte("2020TEST02"))}
	h, err := New(data, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	address := analysis.ProfilePath + string(data.PersonID[0][:])
	page := get(address).Body.String()
	checkImage(t, get, metaTag(t, page, "og:image"))
	shared := get(address + "?chart=progress").Body.String()
	if title := metaTag(t, shared, "og:title"); !strings.Contains(title, " | ") {
		t.Errorf("title %q does not start with the chart", title)
	}
	image := metaTag(t, shared, "og:image")
	checkImage(t, get, image)
	if w := get(strings.TrimPrefix(image, "https://example.com")); w.Header().Get("X-Robots-Tag") != "noindex" {
		t.Error("the images of people must stay out of search engines")
	}
}

func checkImage(t *testing.T, get func(string) *httptest.ResponseRecorder, address string) {
	t.Helper()
	w := get(strings.TrimPrefix(address, "https://example.com"))
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("%s: status %d, type %s", address, w.Code, w.Header().Get("Content-Type"))
	}
	if size, err := png.DecodeConfig(w.Body); err != nil || size.Width != sharecard.Width || size.Height != sharecard.Height {
		t.Errorf("%s: image of %dx%d, error %v", address, size.Width, size.Height, err)
	}
}
