package web

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/sharecard"
)

const (
	chartImagePrefix = "/chart-image/"
	chartParameter   = "chart"
	shareWait        = 10 * time.Second
)

type sendChart func(http.ResponseWriter, *http.Request, *chart.Chart)

// shareTags are what other sites read to show a link.
type shareTags struct {
	Title, Description, URL, Image, Alt string
}

// imagePath gives the picture of the chart whose data is at csvPath.
func imagePath(csvPath string) string {
	return chartImagePrefix + strings.TrimSuffix(strings.TrimPrefix(csvPath, analysis.ChartDataPrefix), ".csv") + ".png"
}

// pictured puts a chart in the tags of its page. Other sites keep an image by its address,
// so each export gets a new one.
func (t shareTags) pictured(l locale.Locale, site, csvPath, exportDate string, c *chart.Chart) shareTags {
	t.Image = site + imagePath(csvPath) + "?v=" + exportDate
	t.Alt = l.Text("%s chart", l.Text(c.Title))
	return t
}

// about makes the chart the subject of the link, not only its picture.
func (t shareTags) about(l locale.Locale, c *chart.Chart) shareTags {
	t.Title = l.Text(c.Title) + " | " + t.Title
	t.Description = l.Text(c.Note)
	t.URL += "?" + chartParameter + "=" + c.ID
	return t
}

// leadChart is the picture of a page when the link does not name a chart.
func (p page) leadChart() *chart.Chart {
	switch {
	case p.Countries != nil:
		return p.Countries.Chart
	case p.Charts != nil && len(p.Charts.Charts) > 0:
		return p.Charts.Charts[0]
	case p.Charts != nil && len(p.Charts.Cards) > 0:
		return p.Charts.Cards[0]
	case p.Profile != nil:
		if charts := shareable(p.Profile); len(charts) > 0 {
			return charts[0]
		}
	}
	return nil
}

func shareable(v *analysis.ProfileView) []*chart.Chart {
	if v.Duel != nil {
		return v.Duel.Charts()
	}
	return v.Charts()
}

func findChart(charts []*chart.Chart, id string) *chart.Chart {
	if i := slices.IndexFunc(charts, func(c *chart.Chart) bool { return c.ID == id }); i >= 0 && id != "" {
		return charts[i]
	}
	return nil
}

func renderTags(t *template.Template, tags shareTags) ([]byte, error) {
	var buf bytes.Buffer
	err := t.ExecuteTemplate(&buf, "share-tags", tags)
	return buf.Bytes(), err
}

// withTags changes the tags of a page that is already rendered.
func (p staticPage) withTags(t *template.Template, tags shareTags) (staticPage, error) {
	body, err := decompress(p.body)
	if err != nil {
		return p, err
	}
	old, err := renderTags(t, p.share)
	if err != nil {
		return p, err
	}
	replacement, err := renderTags(t, tags)
	if err != nil {
		return p, err
	}
	if !bytes.Contains(body, old) {
		return p, errors.New("the page does not have its share tags")
	}
	writer, err := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
	if err != nil {
		return p, err
	}
	changed, err := compressPage(writer, bytes.Replace(body, old, replacement, 1), p.language)
	changed.share = tags
	return changed, err
}

func serveShareImage(s *sharecard.Painter, w http.ResponseWriter, r *http.Request, c *chart.Chart, l locale.Locale, etag, exportDate string) {
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("ETag", etag)
	w.Header().Set("Content-Type", "image/png")
	if strings.Contains(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), shareWait)
	defer cancel()
	body, err := s.Draw(ctx, c, l, exportDate)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			log.Printf("draw %s: %v", r.URL.Path, err)
		}
		w.Header().Del("ETag")
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
		return
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
}

// pageCharts finds a chart of a page by the English address of its data.
func pageCharts(pages []page) map[string]*chart.Chart {
	charts := make(map[string]*chart.Chart)
	for _, p := range pages {
		for _, c := range p.charts() {
			charts[path.Join(analysis.ChartDataPrefix, p.Canonical, c.ID+".csv")] = c
			if c.Forget != nil {
				c.Forget()
			}
		}
	}
	return charts
}

// addShareImages serves the charts of the pages that are the same for everyone. They are drawn
// when somebody asks, because there are tens of thousands and few are ever shared.
func addShareImages(mux *http.ServeMux, painter *sharecard.Painter, charts map[string]*chart.Chart, locales []locale.Locale, etag string, date func(locale.Locale) string) {
	for _, l := range locales {
		if l.Tag != "en" && len(l.Translated) == 0 {
			continue
		}
		prefix := chartImagePrefix + strings.TrimPrefix(analysis.CSVPath(l, analysis.ChartDataPrefix), analysis.ChartDataPrefix)
		mux.HandleFunc("GET "+prefix, func(w http.ResponseWriter, r *http.Request) {
			name, isImage := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, prefix), ".png")
			c := charts[analysis.ChartDataPrefix+name+".csv"]
			if c == nil || !isImage {
				http.NotFound(w, r)
				return
			}
			if l.Tag != "en" {
				c = chart.Localize(l, c)
			}
			serveShareImage(painter, w, r, c, l, localETag(l, etag), date(l))
		})
	}
}
