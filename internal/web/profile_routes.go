package web

import (
	"compress/gzip"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/sharecard"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func addProfileRoutes(mux *http.ServeMux, index *analysis.ProfileIndex, people *personSearch, rd *renderer, painter *sharecard.Painter, l locale.Locale, compare bool) {
	etag, exportDate := localETag(l, rd.etag()), rd.exportDate()
	sendImage := func(w http.ResponseWriter, r *http.Request, c *chart.Chart) {
		serveShareImage(painter, w, r, c, l, etag, rd.date(l))
	}
	compressors := sync.Pool{New: func() any {
		writer, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed) // only an unknown level fails
		return writer
	}}
	landing := analysis.ProfileView{Examples: index.Examples(), Compare: compare}
	search := href(l, analysis.LevelPath+"/search")
	localProfilePath := href(l, analysis.ProfilePath)
	notFound := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
		w.Header().Set("Content-Language", l.Tag)
		http.Error(w, l.Text("Page not found"), http.StatusNotFound)
	}
	sendProfile := func(w http.ResponseWriter, r *http.Request, address string, status int, view *analysis.ProfileView) {
		lookup := r.URL.Path == search || r.Method == http.MethodPost
		noindex := lookup || view.Person != nil || view.Duel != nil || status != http.StatusOK
		w.Header().Set("Content-Language", l.Tag)
		w.Header().Add("Vary", "Accept-Encoding")
		shared := findChart(shareable(view), r.URL.Query().Get(chartParameter))
		etag := etag
		if shared != nil {
			etag = strings.TrimSuffix(etag, `"`) + "-" + shared.ID + `"`
		}
		tag, gzipped := etag, acceptsGzip(r.Header.Values("Accept-Encoding"))
		if gzipped {
			tag = strings.TrimSuffix(etag, `"`) + `-gzip"`
		}
		if !lookup {
			w.Header().Set("ETag", tag)
		}
		if noindex {
			w.Header().Set("X-Robots-Tag", "noindex")
		}
		if !lookup && status == http.StatusOK && strings.Contains(r.Header.Get("If-None-Match"), tag) {
			setCache(w.Header())
			w.WriteHeader(http.StatusNotModified)
			return
		}
		title := l.Text(analysis.ProfileName)
		if view.Person != nil {
			title = view.Person.Name + " - " + title
		}
		if view.Directory != nil {
			title = l.Text("Competitions in common - %s", title)
		}
		if view.Duel != nil {
			title = l.Text("Comparison: %s", view.Duel.Title())
		}
		body, err := rd.render(page{Title: title, Canonical: address, Section: analysis.ProfileName, Profile: view, NoIndex: noindex, Shared: shared}, l)
		if err != nil {
			log.Printf("render %s: %v", address, err)
			http.Error(w, l.Text("Could not render profile"), http.StatusInternalServerError)
			return
		}
		if gzipped {
			writer := compressors.Get().(*gzip.Writer)
			body, err = compress(writer, body)
			compressors.Put(writer)
			if err != nil {
				log.Printf("compress %s: %v", address, err)
				http.Error(w, l.Text("Could not render profile"), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Encoding", "gzip")
		}
		if lookup {
			writeHTML(w, status, body)
		} else {
			send(w, status, body)
		}
	}
	mux.HandleFunc("GET "+search, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		query := r.URL.Query()
		if !query.Has("page") {
			sendProfile(w, r, analysis.LevelPath, http.StatusOK, &landing)
			return
		}
		id := analysis.CleanWCAID(query.Get("page"))
		if id == "" {
			view := landing
			view.Error = "Enter a WCA ID such as 2012PARK03: four digits, four letters and two digits."
			sendProfile(w, r, "", http.StatusBadRequest, &view)
			return
		}
		http.Redirect(w, r, localProfilePath+id, http.StatusSeeOther)
	})
	person := func(w http.ResponseWriter, r *http.Request) {
		raw, event := r.PathValue("id"), r.PathValue("event")
		id := analysis.CleanWCAID(raw)
		if id != "" && raw != id {
			address := analysis.ProfilePath + id
			if event != "" && slices.ContainsFunc(index.Data.Events, func(e snapshot.Event) bool { return e.ID == event }) {
				address += "/" + event
			}
			http.Redirect(w, r, href(l, address), http.StatusMovedPermanently)
			return
		}
		view := landing
		view.ID, view.Error = id, "This WCA ID is not in the current results export. Check the ID, or try one of the profiles below."
		if id != "" {
			if n, ok := index.Find(id); ok {
				if p, ok := index.Build(n, event, l); ok {
					p.Encounters = index.Encounters(n, l)
					sendProfile(w, r, analysis.ProfilePath+strings.TrimPrefix(r.URL.Path, localProfilePath), http.StatusOK, p)
					return
				}
				view.Error = "There is no valid result in that event for this profile."
			}
		}
		sendProfile(w, r, "", http.StatusNotFound, &view)
	}
	mux.HandleFunc("GET "+localProfilePath+"{id}", person)
	mux.HandleFunc("GET "+localProfilePath+"{id}/{event}", person)
	mux.HandleFunc("GET "+localProfilePath+"{id}/shared", func(w http.ResponseWriter, r *http.Request) {
		raw := r.PathValue("id")
		id := analysis.CleanWCAID(raw)
		if id == "" {
			notFound(w, r)
			return
		}
		person, ok := index.Find(id)
		if !ok {
			notFound(w, r)
			return
		}
		page := 1
		query := r.URL.Query()
		if query.Has("page") {
			var err error
			page, err = strconv.Atoi(query.Get("page"))
			if err != nil || page < 1 || page > (len(index.Data.PersonID)+analysis.SharedPageSize-1)/analysis.SharedPageSize {
				notFound(w, r)
				return
			}
		}
		address := analysis.SharedPath(id, page)
		if raw != id || query.Has("page") && (page == 1 || query.Get("page") != strconv.Itoa(page)) {
			http.Redirect(w, r, href(l, address), http.StatusMovedPermanently)
			return
		}
		peers, ok := index.SharedPage(person, page, l)
		if !ok {
			notFound(w, r)
			return
		}
		card := index.Person(person)
		sendProfile(w, r, address, http.StatusOK, &analysis.ProfileView{Person: &card, Directory: peers})
	})
	addDuelRoutes(mux, index, people, sendProfile, notFound, l, etag, exportDate, sendImage)
	serveCharts(mux, analysis.CSVPath(l, "/chart-data"+analysis.ProfilePath)+"{id}/{file}", func(r *http.Request, name string) []*chart.Chart {
		id := r.PathValue("id")
		if analysis.CleanWCAID(id) != id || id == "" {
			return nil
		}
		chartType, event, ok := strings.Cut(name, "-")
		if name != "years" && name != "events" && (!ok || event == "" || !slices.Contains([]string{"position", "progress", "recent", "yearly"}, chartType)) {
			return nil
		}
		if n, ok := index.Find(id); ok {
			if p, ok := index.Build(n, event, l); ok {
				return p.Charts()
			}
		}
		return nil
	}, notFound, l, etag, exportDate, sendImage)
}

// serveCharts serves the data and the images of the charts that are built for each request.
func serveCharts(mux *http.ServeMux, pattern string, build func(r *http.Request, name string) []*chart.Chart, notFound http.HandlerFunc, l locale.Locale, etag, exportDate string, sendImage sendChart) {
	find := func(r *http.Request, extension string) *chart.Chart {
		name, ok := strings.CutSuffix(r.PathValue("file"), extension)
		if !ok {
			return nil
		}
		charts := build(r, name)
		if i := slices.IndexFunc(charts, func(c *chart.Chart) bool { return c.Name == name }); i >= 0 {
			return charts[i]
		}
		return nil
	}
	mux.HandleFunc("GET "+pattern, func(w http.ResponseWriter, r *http.Request) {
		c := find(r, ".csv")
		if c == nil {
			notFound(w, r)
			return
		}
		body, err := chart.CSV(c)
		if err != nil {
			log.Printf("export profile chart: %v", err)
			http.Error(w, l.Text("Could not export chart"), http.StatusInternalServerError)
			return
		}
		serveCSV(w, r, body, etag, exportDate, l)
	})
	mux.HandleFunc("GET "+chartImagePrefix+strings.TrimPrefix(pattern, analysis.ChartDataPrefix), func(w http.ResponseWriter, r *http.Request) {
		c := find(r, ".png")
		if c == nil {
			notFound(w, r)
			return
		}
		w.Header().Set("X-Robots-Tag", "noindex")
		sendImage(w, r, c)
	})
}
