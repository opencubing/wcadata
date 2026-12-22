package web

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func peopleToFind() *personSearch {
	s := &snapshot.Snapshot{Countries: []snapshot.Country{{ISO2: "ES", Name: "Aland"}}}
	for i, name := range []string{"Ana Pérez", "Łukasz Peres", "Li Wei (李伟)", "김민 (Min Kim)", "Ana Perezoso", "Nobody Pérez"} {
		s.PersonID = append(s.PersonID, snapshot.PersonID([]byte(fmt.Sprintf("2020TE%04d", i))))
		s.PersonName.Append(name)
		s.PersonCountry = append(s.PersonCountry, 0)
	}
	return newPersonSearch(s, []int{3, 1, 2, 5, 9, 0})
}

func TestFindPeople(t *testing.T) {
	s := peopleToFind()
	for text, want := range map[string]string{
		"perez":               "Ana Perezoso, Ana Pérez",
		"PÉREZ  ana":          "Ana Perezoso, Ana Pérez",
		"lukasz":              "Łukasz Peres",
		"erez":                "",
		"伟":                   "Li Wei (李伟)",
		"김민":                  "김민 (Min Kim)",
		"2020te0001":          "Łukasz Peres",
		"ana lukasz":          "",
		"a":                   "",
		"":                    "",
		"' \n 2020":           "Ana Perezoso, 김민 (Min Kim), Ana Pérez, Li Wei (李伟), Łukasz Peres",
		"a b c d e f g h ana": "",
	} {
		found, total := s.find(text)
		var names []string
		for _, p := range found {
			names = append(names, p.Name)
		}
		if got := strings.Join(names, ", "); got != want || total != len(found) {
			t.Errorf("%q: got %s and a total of %d, want %s", text, got, total, want)
		}
	}
}

func TestSearchPeople(t *testing.T) {
	s := peopleToFind()
	for text, want := range map[string]string{
		"lukasz":                              `200 {"total":1,"people":[{"i":"2020TE0001","n":"Łukasz Peres","c":"es"}]}`,
		"x":                                   `200 {"total":0,"people":null}`,
		"\xff":                                "400 Invalid search\n",
		strings.Repeat("a", maxSearchBytes+1): "400 Invalid search\n",
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("POST", searchPeoplePath, strings.NewReader(text)))
		if got := fmt.Sprint(w.Code, " ", w.Body.String()); got != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%.10q: got %s, want %s", text, got, want)
		}
	}
}

func BenchmarkFindPeople(b *testing.B) {
	s := &snapshot.Snapshot{Countries: []snapshot.Country{{}}}
	const people = 300_000
	visits := make([]int, people)
	for i := range people {
		visits[i] = 1
		s.PersonID = append(s.PersonID, snapshot.PersonID([]byte(fmt.Sprintf("%010d", i))))
		s.PersonName.Append(fmt.Sprintf("María %c%c González", 'a'+i%26, 'a'+i/26%26))
		s.PersonCountry = append(s.PersonCountry, 0)
	}
	search := newPersonSearch(s, visits)
	for _, text := range []string{"ma", "ma go", "zz maria", "nobody"} {
		b.Run(text, func(b *testing.B) {
			for b.Loop() {
				search.find(text)
			}
		})
	}
}
