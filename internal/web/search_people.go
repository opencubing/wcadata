package web

import (
	"bytes"
	"cmp"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	searchPeoplePath = searchPrefix + "people"
	searchPeople     = 8
	maxSearchBytes   = 320 // the 80 characters that the field accepts
	maxSearchWords   = 8
)

type personSearch struct {
	data   *snapshot.Snapshot
	people []uint32 // most competitions first
	names  []byte   // of those people, each one after a line feed
	starts []int    // one more than there are people
}

type personMatch struct {
	ID   string `json:"i"`
	Name string `json:"n"`
	Icon string `json:"c"`
}

// NFKD leaves these letters whole. search-2.js folds what people type in the same way.
var searchLetters = strings.NewReplacer("ı", "i", "ł", "l", "đ", "d", "ø", "o", "ß", "ss", "×", "x")

func searchWords(text string) []string {
	text = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.M, r) {
			return -1
		}
		return r
	}, strings.ToLower(norm.NFKD.String(text)))
	return strings.FieldsFunc(searchLetters.Replace(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
}

func newPersonSearch(data *snapshot.Snapshot, visits []int) *personSearch {
	s := &personSearch{data: data}
	for p, n := range visits {
		if n > 0 {
			s.people = append(s.people, uint32(p))
		}
	}
	slices.SortStableFunc(s.people, func(a, b uint32) int { return cmp.Compare(visits[b], visits[a]) })
	for _, p := range s.people {
		s.starts = append(s.starts, len(s.names))
		s.names = append(s.names, '\n')
		for _, word := range append(searchWords(data.PersonName.At(int(p))), strings.ToLower(string(data.PersonID[p][:]))) {
			s.names = append(append(s.names, ' '), word...)
		}
	}
	s.starts = append(s.starts, len(s.names))
	return s
}

func (s *personSearch) find(text string) (found []personMatch, total int) {
	words := searchWords(text)
	if len(words) == 0 || len(words) > maxSearchWords {
		return nil, 0
	}
	longest := ""
	for i, word := range words {
		// Names in Chinese, Japanese and Korean have no spaces between words.
		if word[0] < utf8.RuneSelf {
			words[i] = " " + word
		}
		if len(words[i]) > len(longest) {
			longest = words[i]
		}
	}
	if len(longest) < 3 {
		return nil, 0
	}
	for from, i := 0, 0; ; {
		at := bytes.Index(s.names[from:], []byte(longest))
		if at < 0 {
			return found, total
		}
		for s.starts[i+1] <= from+at {
			i++
		}
		name := s.names[s.starts[i]:s.starts[i+1]]
		if !slices.ContainsFunc(words, func(word string) bool { return !bytes.Contains(name, []byte(word)) }) {
			total++
			if len(found) < searchPeople {
				p := s.people[i]
				found = append(found, personMatch{string(s.data.PersonID[p][:]), s.data.PersonName.At(int(p)),
					strings.ToLower(s.data.Countries[s.data.PersonCountry[p]].ISO2)})
			}
		}
		from = s.starts[i+1]
	}
}

// What people type goes in the body, because addresses end up in the logs of the services in between.
func (s *personSearch) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	text, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSearchBytes))
	if err != nil || !utf8.Valid(text) {
		http.Error(w, "Invalid search", http.StatusBadRequest)
		return
	}
	found, total := s.find(string(text))
	body, err := json.Marshal(struct {
		Total  int           `json:"total"`
		People []personMatch `json:"people"`
	}{total, found})
	if err != nil {
		http.Error(w, "Could not search", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}
