package web

import (
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func addProfileRoutes(mux *http.ServeMux, index *profileIndex, render func(page) ([]byte, error), etag string, compare bool, exportDate string) {
	landing := profileView{Examples: index.examples(), Compare: compare}
	sendProfile := func(w http.ResponseWriter, r *http.Request, address string, status int, view *profileView) {
		lookup := r.URL.Path == levelPath+"/search"
		if !lookup {
			w.Header().Set("ETag", etag)
		}
		if view.Person != nil {
			w.Header().Set("X-Robots-Tag", "noindex")
		}
		if !lookup && status == http.StatusOK && strings.Contains(r.Header.Get("If-None-Match"), etag) {
			setCache(w.Header())
			w.WriteHeader(http.StatusNotModified)
			return
		}
		title := profileName
		if view.Person != nil {
			title = view.Person.Name + " - " + title
		}
		if view.Directory != nil {
			title = "Competitions in common - " + title
		}
		body, err := render(page{Title: title, Canonical: address, Section: profileName, Profile: view})
		if err != nil {
			log.Printf("render %s: %v", address, err)
			http.Error(w, "Could not render profile", http.StatusInternalServerError)
			return
		}
		if lookup {
			writeHTML(w, status, body)
		} else {
			send(w, status, body)
		}
	}
	mux.HandleFunc("GET "+levelPath+"/search", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		query := r.URL.Query()
		if !query.Has("page") {
			sendProfile(w, r, levelPath, http.StatusOK, &landing)
			return
		}
		id := cleanWCAID(query.Get("page"))
		if id == "" {
			view := landing
			view.Error = "Enter a WCA ID such as 2012PARK03: four digits, four letters and two digits."
			sendProfile(w, r, "", http.StatusBadRequest, &view)
			return
		}
		http.Redirect(w, r, profilePath+id, http.StatusSeeOther)
	})
	person := func(w http.ResponseWriter, r *http.Request) {
		raw, event := r.PathValue("id"), r.PathValue("event")
		id := cleanWCAID(raw)
		if id != "" && raw != id {
			address := profilePath + id
			if event != "" && slices.ContainsFunc(index.data.Events, func(e snapshot.Event) bool { return e.ID == event }) {
				address += "/" + event
			}
			http.Redirect(w, r, address, http.StatusMovedPermanently)
			return
		}
		view := landing
		view.ID, view.Error = id, "This WCA ID is not in the current results export. Check the ID, or try one of the profiles below."
		if id != "" {
			if n, ok := index.find(id); ok {
				if p, ok := index.build(n, event); ok {
					p.Encounters = index.encounters(n)
					sendProfile(w, r, r.URL.Path, http.StatusOK, p)
					return
				}
				view.Error = "There is no valid result in that event for this profile."
			}
		}
		sendProfile(w, r, "", http.StatusNotFound, &view)
	}
	mux.HandleFunc("GET "+profilePath+"{id}", person)
	mux.HandleFunc("GET "+profilePath+"{id}/{event}", person)
	mux.HandleFunc("GET "+profilePath+"{id}/shared", func(w http.ResponseWriter, r *http.Request) {
		raw := r.PathValue("id")
		id := cleanWCAID(raw)
		if id == "" {
			http.NotFound(w, r)
			return
		}
		person, ok := index.find(id)
		if !ok {
			http.NotFound(w, r)
			return
		}
		page := 1
		query := r.URL.Query()
		if query.Has("page") {
			var err error
			page, err = strconv.Atoi(query.Get("page"))
			if err != nil || page < 1 || page > (len(index.data.PersonID)+sharedPageSize-1)/sharedPageSize {
				http.NotFound(w, r)
				return
			}
		}
		address := sharedPath(id, page)
		if raw != id || query.Has("page") && (page == 1 || query.Get("page") != strconv.Itoa(page)) {
			http.Redirect(w, r, address, http.StatusMovedPermanently)
			return
		}
		peers, ok := index.sharedPage(person, page)
		if !ok {
			http.NotFound(w, r)
			return
		}
		card := index.person(person)
		sendProfile(w, r, address, http.StatusOK, &profileView{Person: &card, Directory: peers})
	})
	mux.HandleFunc("GET /chart-data"+profilePath+"{id}/{file}", func(w http.ResponseWriter, r *http.Request) {
		id, file := r.PathValue("id"), r.PathValue("file")
		name, ok := strings.CutSuffix(file, ".csv")
		if !ok || cleanWCAID(id) != id || id == "" {
			http.NotFound(w, r)
			return
		}
		chartType, event, ok := strings.Cut(name, "-")
		if !ok || event == "" || (chartType != "position" && chartType != "progress" && chartType != "recent") {
			http.NotFound(w, r)
			return
		}
		if n, ok := index.find(id); ok {
			if p, ok := index.build(n, event); ok {
				for _, c := range present(p.Position, p.Progress, p.Recent) {
					if c.Name != name {
						continue
					}
					body, err := chartCSV(c)
					if err != nil {
						log.Printf("export profile chart: %v", err)
						http.Error(w, "Could not export chart", http.StatusInternalServerError)
						return
					}
					w.Header().Set("X-Robots-Tag", "noindex")
					chartData(map[string][]byte{r.URL.Path: body}, etag, exportDate)(w, r)
					return
				}
			}
		}
		http.NotFound(w, r)
	})
}
