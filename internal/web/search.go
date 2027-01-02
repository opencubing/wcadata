package web

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const searchPrefix = "/search/"

// What people type instead of the official name.
var countryNicknames = map[string]string{"gb": "UK", "us": "USA"}

type searchPage struct {
	Kind   string        `json:"k"`
	Path   string        `json:"p"`
	Title  string        `json:"t"`
	Icon   string        `json:"i,omitempty"`
	Words  string        `json:"w,omitempty"`
	Charts []searchChart `json:"c,omitempty"`
}

type searchChart struct {
	ID    string `json:"i"`
	Title string `json:"t"`
	Words string `json:"w,omitempty"`
}

func searchPath(l locale.Locale) string { return searchPrefix + strings.ToLower(l.Tag) + ".json" }

func addSearchIndexes(mux *http.ServeMux, pages []page, events []snapshot.Event, locales []locale.Locale, etag string) error {
	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return err
	}
	for _, l := range locales {
		body, err := json.Marshal(searchIndex(l, pages, events))
		if err != nil {
			return fmt.Errorf("build %s search index: %w", l.Tag, err)
		}
		index, err := compressPage(writer, body, l.Tag)
		if err != nil {
			return fmt.Errorf("compress %s search index: %w", l.Tag, err)
		}
		index.kind = "application/json"
		mux.HandleFunc("GET "+searchPath(l), func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Robots-Tag", "noindex")
			index.serve(w, r, etag)
		})
	}
	return nil
}

func searchIndex(l locale.Locale, pages []page, events []snapshot.Event) []searchPage {
	index := make([]searchPage, 0, len(pages))
	listed := map[*chart.Chart]bool{}
	// Equal matches keep this order.
	pages = slices.SortedStableFunc(slices.Values(pages), func(a, b page) int { return cmp.Compare(a.searchOrder(), b.searchOrder()) })
	for _, p := range pages {
		entry := searchPage{Kind: "page", Path: href(l, p.Canonical), Title: l.Text(p.Title)}
		if p.metadata != nil {
			entry.Title, _ = p.metadata(l)
		}
		var charts []*chart.Chart
		switch {
		case p.Countries != nil:
			entry.Kind, entry.Icon = "chart", p.Countries.WCAEvent.ID
		case p.Home != nil && p.Home.Year == 0:
			// The other charts of the front page live in the sections.
			charts = p.Home.Cards
		case p.Home != nil:
			charts = p.charts()
		case p.Charts != nil:
			s := p.Charts
			if s.Introduction != nil {
				entry.Title, _ = s.Introduction(l)
			}
			entry.Words, charts = l.Text(s.Name), p.charts()
			switch {
			case s.Name == analysis.CompareName:
				entry.Kind, entry.Icon, charts = "chart", path.Base(s.Path), nil
			case strings.HasPrefix(s.Path, "/events/"):
				entry.Kind, entry.Icon = "event", s.Icon
			case strings.HasPrefix(s.Path, "/countries/") && s.Icon != "":
				entry.Kind, entry.Icon, charts = "country", s.Icon, nil
				entry.Words = s.Heading + " " + countryNicknames[s.Icon]
			}
		}
		if i := slices.IndexFunc(events, func(e snapshot.Event) bool { return e.ID == entry.Icon }); i >= 0 {
			entry.Words = strings.Join([]string{l.Text(events[i].Name), events[i].Name, analysis.ShortNames[entry.Icon], entry.Icon}, " ")
		}
		for _, c := range charts {
			if !listed[c] {
				listed[c] = true
				entry.Charts = append(entry.Charts, searchChart{c.ID, l.Text(c.Title), l.Text(c.Name)})
			}
		}
		index = append(index, entry)
	}
	return index
}

func (p page) searchOrder() int {
	switch {
	case p.Home != nil && p.Home.Year != 0:
		return 10_000 - p.Home.Year
	case p.Countries != nil, p.Charts != nil && p.Charts.Name == analysis.CompareName:
		return 1
	}
	return 0
}
