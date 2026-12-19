// Package web renders the pages of the site from a snapshot.
package web

import (
	"bytes"
	"cmp"
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// pageSize is how many entries a ranking page shows.
const pageSize = 100

//go:embed page.html
var pageHTML string

// shortNames are the usual abbreviations of the events. An event that is not
// here shows its full name.
var shortNames = map[string]string{
	"222": "2x2", "333": "3x3", "444": "4x4", "555": "5x5", "666": "6x6", "777": "7x7",
	"333bf": "3BLD", "444bf": "4BLD", "555bf": "5BLD", "333mbf": "MBLD", "333fm": "FMC", "333oh": "OH",
	"clock": "Clock", "minx": "Mega", "pyram": "Pyra", "skewb": "Skewb", "sq1": "SQ-1", "fto": "FTO",
	"333ft": "Feet", "magic": "Magic", "mmagic": "M. Magic", "333mbo": "Old MBLD",
}

// site answers requests for one snapshot.
type site struct {
	data     *snapshot.Snapshot
	template *template.Template
	version  string
	etag     string
	events   []event  // those with results, in official order
	regions  []region // those with results, continents first
	years    []int    // those with results, newest first
}

type event struct {
	snapshot.Event
	index      int
	hasAverage bool
}

type region struct {
	Slug, Name string
	Continent  bool
	region     snapshot.Region
}

// view is a ranking that someone can ask for.
type view struct {
	event  event
	kind   snapshot.Kind
	region region // the zero value is the world
	year   int    // 0 is all time
	page   int    // starts at 1
}

// New returns the handler of the site. The snapshot must stay open while the
// handler is in use.
func New(data *snapshot.Snapshot, version string) (http.Handler, error) {
	t, err := template.New("page").Parse(pageHTML)
	if err != nil {
		return nil, err
	}
	s := &site{
		data:     data,
		template: t,
		version:  version,
		// A page depends only on its address, the release and the data.
		etag: fmt.Sprintf(`"%s-%d"`, version, data.ExportDate.Unix()),
	}
	if err := s.findFilters(); err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /rankings/{event}/{kind}", s.rankings)
	mux.HandleFunc("GET /", s.notFound)
	// cmd/deploy compares this body with the version it has just installed.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(version))
	})
	return mux, nil
}

// findFilters lists the events, regions and years that have results.
func (s *site) findFilters() error {
	years := map[int]bool{}
	for i, e := range s.data.Events {
		single, err := s.data.Ranking(i, snapshot.Single, 0)
		if err != nil {
			return err
		}
		average, err := s.data.Ranking(i, snapshot.Average, 0)
		if err != nil {
			return err
		}
		if len(single.Result) == 0 {
			continue
		}
		s.events = append(s.events, event{e, i, len(average.Result) > 0})
		for year := s.data.FirstYear; year <= s.data.LastYear; year++ {
			r, err := s.data.Ranking(i, snapshot.Single, year)
			if err != nil {
				return err
			}
			years[year] = years[year] || len(r.Result) > 0
		}
	}
	if len(s.events) == 0 {
		return fmt.Errorf("the snapshot has no rankings")
	}
	for year := s.data.LastYear; year >= s.data.FirstYear; year-- {
		if years[year] {
			s.years = append(s.years, year)
		}
	}

	countries := make([]bool, len(s.data.Countries))
	for _, c := range s.data.ResultCountry {
		countries[c] = true
	}
	continents := make([]bool, len(s.data.Continents))
	for i, c := range s.data.Countries {
		if countries[i] {
			continents[c.Continent] = true
			s.regions = append(s.regions, region{strings.ToLower(c.ISO2), c.Name, false, snapshot.InCountry(i)})
		}
	}
	for i, c := range s.data.Continents {
		if continents[i] {
			slug := strings.ReplaceAll(strings.ToLower(c.Name), " ", "-")
			s.regions = append(s.regions, region{slug, c.Name, true, snapshot.InContinent(i)})
		}
	}
	slices.SortFunc(s.regions, func(a, b region) int {
		if a.Continent != b.Continent {
			if a.Continent {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return nil
}

// home shows the first ranking.
func (s *site) home(w http.ResponseWriter, r *http.Request) {
	s.serve(w, r, view{event: s.events[0], page: 1})
}

func (s *site) rankings(w http.ResponseWriter, r *http.Request) {
	v, ok := s.parse(r)
	if !ok {
		s.notFound(w, r)
		return
	}
	s.serve(w, r, v)
}

// parse accepts only values that lead to a page, each written in one way: every
// accepted address is one more page in the cache.
func (s *site) parse(r *http.Request) (v view, ok bool) {
	i := slices.IndexFunc(s.events, func(e event) bool { return e.ID == r.PathValue("event") })
	if i < 0 {
		return v, false
	}
	v.event = s.events[i]
	switch r.PathValue("kind") {
	case "single":
	case "average":
		if !v.event.hasAverage {
			return v, false
		}
		v.kind = snapshot.Average
	default:
		return v, false
	}

	query := r.URL.Query()
	for _, name := range []string{"region", "year", "page"} {
		if len(query[name]) > 1 {
			return v, false
		}
	}
	// The filter form sends an empty value for the world and for all time.
	if slug := query.Get("region"); slug != "" {
		i := slices.IndexFunc(s.regions, func(r region) bool { return r.Slug == slug })
		if i < 0 {
			return v, false
		}
		v.region = s.regions[i]
	}
	if text := query.Get("year"); text != "" {
		i := slices.IndexFunc(s.years, func(year int) bool { return strconv.Itoa(year) == text })
		if i < 0 {
			return v, false
		}
		v.year = s.years[i]
	}
	v.page = 1
	if text := query.Get("page"); text != "" {
		page, err := strconv.Atoi(text)
		if err != nil || page < 2 || page > 1_000_000 || strconv.Itoa(page) != text {
			return v, false
		}
		v.page = page
	}
	return v, true
}

// path returns the address of a view.
func (v view) path() string {
	kind := "single"
	if v.kind == snapshot.Average {
		kind = "average"
	}
	path := "/rankings/" + url.PathEscape(v.event.ID) + "/" + kind
	query := url.Values{}
	if v.region.Slug != "" {
		query.Set("region", v.region.Slug)
	}
	if v.year != 0 {
		query.Set("year", strconv.Itoa(v.year))
	}
	if v.page > 1 {
		query.Set("page", strconv.Itoa(v.page))
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return path
}

// page is what the template shows.
type page struct {
	Title      string
	Version    string
	Canonical  string // empty when there is no ranking
	Events     []link
	ExportDate string

	Event    string
	Summary  string
	Kinds    []link
	Action   string
	Regions  []region
	Region   string
	Years    []int
	Year     int
	Rows     []row
	Range    string
	Previous string
	Next     string
}

type link struct {
	Path, Text, Title string
	Current           bool
}

type row struct {
	Rank            string
	Person, WCAID   string
	Country         string
	Value, Detail   string
	Competition, ID string
	Date            string
}

func (s *site) serve(w http.ResponseWriter, r *http.Request, v view) {
	header := w.Header()
	header.Set("ETag", s.etag)
	setCache(header)
	if strings.Contains(r.Header.Get("If-None-Match"), s.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	ranking, err := s.data.Ranking(v.event.index, v.kind, v.year)
	if err != nil {
		s.fail(w, err)
		return
	}
	entries, total := s.data.Page(ranking, v.kind, v.region.region, (v.page-1)*pageSize, pageSize)
	if len(entries) == 0 && v.page > 1 {
		header.Del("ETag")
		s.notFound(w, r)
		return
	}
	s.write(w, http.StatusOK, s.rankingPage(v, entries, total))
}

func (s *site) rankingPage(v view, entries []snapshot.Entry, total int) page {
	kind := "single"
	if v.kind == snapshot.Average {
		kind = "average"
	}
	place, when := "World", "all time"
	if v.region.Slug != "" {
		place = v.region.Name
	}
	if v.year != 0 {
		when = strconv.Itoa(v.year)
	}
	p := s.basePage(v)
	p.Title = fmt.Sprintf("%s %s ranking: %s, %s", v.event.Name, kind, place, when)
	p.Canonical = v.path()
	p.Event = v.event.Name
	p.Summary = fmt.Sprintf("Best %s of each person. %s, %s.", kind, place, when)

	first := v
	first.page = 1
	single, average := first, first
	single.kind, average.kind = snapshot.Single, snapshot.Average
	if v.event.hasAverage {
		p.Kinds = []link{
			{Path: single.path(), Text: "Single", Current: v.kind == snapshot.Single},
			{Path: average.path(), Text: "Average", Current: v.kind == snapshot.Average},
		}
	}
	p.Action = view{event: v.event, kind: v.kind}.path()
	p.Regions, p.Region = s.regions, v.region.Slug
	p.Years, p.Year = s.years, v.year

	values := s.data.Values(v.kind)
	for _, e := range entries {
		person, competition := int(s.data.ResultPerson[e.Result]), int(s.data.ResultCompetition[e.Result])
		value, detail := formatValue(v.event.Format, v.kind, int(values[e.Result]))
		p.Rows = append(p.Rows, row{
			Rank:        formatCount(e.Rank),
			Person:      s.data.PersonName.At(person),
			WCAID:       string(s.data.PersonID[person][:]),
			Country:     s.data.Countries[s.data.ResultCountry[e.Result]].Name,
			Value:       value,
			Detail:      detail,
			Competition: s.data.CompetitionName.At(competition),
			ID:          s.data.CompetitionID.At(competition),
			Date:        formatDate(s.data.CompetitionDate[competition]),
		})
	}

	start := (v.page - 1) * pageSize
	if total > 0 {
		p.Range = fmt.Sprintf("%s to %s of %s", formatCount(start+1), formatCount(start+len(entries)), formatCount(total))
	}
	if v.page > 1 {
		previous := v
		previous.page--
		p.Previous = previous.path()
	}
	if start+len(entries) < total {
		next := v
		next.page++
		p.Next = next.path()
	}
	return p
}

// basePage fills what every page shows. Event links keep the filters of v.
func (s *site) basePage(v view) page {
	p := page{
		Version:    s.version,
		ExportDate: s.data.ExportDate.UTC().Format("January 2, 2006"),
	}
	for _, e := range s.events {
		to := view{event: e, region: v.region, year: v.year, page: 1}
		if e.hasAverage {
			to.kind = v.kind
		}
		text := cmp.Or(shortNames[e.ID], e.Name)
		p.Events = append(p.Events, link{Path: to.path(), Text: text, Title: e.Name, Current: e.ID == v.event.ID})
	}
	return p
}

func (s *site) notFound(w http.ResponseWriter, r *http.Request) {
	p := s.basePage(view{})
	p.Title = "Page not found"
	setCache(w.Header())
	s.write(w, http.StatusNotFound, p)
}

func (s *site) fail(w http.ResponseWriter, err error) {
	log.Print(err)
	w.Header().Del("ETag")
	w.Header().Set("Cache-Control", "no-store")
	http.Error(w, "Something went wrong. Try again in a moment.", http.StatusInternalServerError)
}

// setCache makes browsers always revalidate. CloudFront keeps a page for a
// minute, and then may serve it once more while it gets the new one, so data
// and releases show up without invalidations.
func setCache(h http.Header) {
	h.Set("Cache-Control", "public, max-age=0, s-maxage=60, stale-while-revalidate=600")
}

// write renders to memory first, so that an error does not send half a page.
func (s *site) write(w http.ResponseWriter, status int, p page) {
	var buf bytes.Buffer
	buf.Grow(64 << 10)
	if err := s.template.Execute(&buf, p); err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

// formatDate writes a YYYYMMDD number for people.
func formatDate(date uint32) string {
	return time.Date(int(date/10000), time.Month(date/100%100), int(date%100), 0, 0, 0, 0, time.UTC).Format("Jan 2, 2006")
}
