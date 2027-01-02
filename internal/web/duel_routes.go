package web

import (
	"net/http"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type sendProfile func(w http.ResponseWriter, r *http.Request, address string, status int, view *analysis.ProfileView)

func addDuelRoutes(mux *http.ServeMux, index *analysis.ProfileIndex, people *personSearch, send sendProfile, notFound http.HandlerFunc, l locale.Locale, etag, exportDate string, sendImage sendChart) {
	local := href(l, analysis.DuelPrefix)
	person := func(r *http.Request, name string) (id string, person int, ok bool) {
		if id = analysis.CleanWCAID(r.PathValue(name)); id != "" {
			person, ok = index.Find(id)
		}
		return id, person, ok
	}
	mux.HandleFunc("GET "+local+"{first}", func(w http.ResponseWriter, r *http.Request) {
		id, first, ok := person(r, "first")
		if !ok {
			notFound(w, r)
			return
		}
		if id != r.PathValue("first") {
			http.Redirect(w, r, href(l, analysis.DuelPrefix+id), http.StatusMovedPermanently)
			return
		}
		send(w, r, analysis.DuelPrefix+id, http.StatusOK, &analysis.ProfileView{Duel: index.DuelStart(first)})
	})
	// What people type goes in the body, because addresses end up in the logs of the services in between.
	mux.HandleFunc("POST "+local+"{first}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		id, first, ok := person(r, "first")
		if !ok {
			notFound(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4*maxSearchBytes) // percent encoding makes it longer
		if err := r.ParseForm(); err != nil {
			notFound(w, r)
			return
		}
		typed := strings.ToValidUTF8(strings.TrimSpace(r.PostForm.Get("person")), "")
		if other := analysis.CleanWCAID(typed); other != "" && other != id {
			if _, ok := index.Find(other); ok {
				http.Redirect(w, r, href(l, analysis.DuelPath(id, other)), http.StatusSeeOther)
				return
			}
		}
		d := &analysis.Duel{People: []analysis.ProfileCard{index.Person(first)}, Query: typed, Searched: true}
		found, _ := people.find(typed)
		for _, match := range found {
			if other, ok := index.Find(match.ID); ok && other != first {
				d.Choices = append(d.Choices, index.DuelChoice(first, other))
			}
		}
		if len(d.Choices) == 0 {
			d.Error = "Nobody else matches. Type a WCA ID, or at least three letters of a name."
		}
		send(w, r, "", http.StatusOK, &analysis.ProfileView{Duel: d})
	})
	pair := func(w http.ResponseWriter, r *http.Request) {
		first, a, okA := person(r, "first")
		second, b, okB := person(r, "second")
		if !okA || !okB || a == b {
			notFound(w, r)
			return
		}
		event := r.PathValue("event")
		address := analysis.DuelPath(first, second)
		if event != "" {
			if !slices.ContainsFunc(index.Data.Events, func(e snapshot.Event) bool { return e.ID == event }) {
				notFound(w, r)
				return
			}
			address += "/" + event
		}
		if first != r.PathValue("first") || second != r.PathValue("second") {
			http.Redirect(w, r, href(l, address), http.StatusMovedPermanently)
			return
		}
		d, ok := index.Duel([2]int{a, b}, event, l)
		if !ok {
			notFound(w, r)
			return
		}
		send(w, r, address, http.StatusOK, &analysis.ProfileView{Duel: d})
	}
	mux.HandleFunc("GET "+local+"{first}/{second}", pair)
	mux.HandleFunc("GET "+local+"{first}/{second}/{event}", pair)
	serveCharts(mux, analysis.CSVPath(l, "/chart-data"+analysis.DuelPrefix)+"{first}/{second}/{file}", func(r *http.Request, name string) []*chart.Chart {
		first, a, okA := person(r, "first")
		second, b, okB := person(r, "second")
		if !okA || !okB || a == b || first != r.PathValue("first") || second != r.PathValue("second") {
			return nil
		}
		_, event, _ := strings.Cut(name, "-")
		if d, ok := index.Duel([2]int{a, b}, event, l); ok {
			return d.Charts()
		}
		return nil
	}, notFound, l, etag, exportDate, sendImage)
}
