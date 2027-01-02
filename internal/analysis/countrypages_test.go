package analysis

import (
	"fmt"
	"strings"
	"testing"
)

func TestSimilarCountries(t *testing.T) {
	var pages []*CountryPage
	for i := range 10 {
		pages = append(pages, &CountryPage{Section: Section{Path: fmt.Sprint("/countries/", i)}})
	}
	linkSimilarCountries(pages)
	for i, want := range map[int]string{0: "123456", 5: "234678", 9: "345678"} {
		got := ""
		for _, l := range pages[i].Index[0].Links {
			got += strings.TrimPrefix(l.Path, "/countries/")
		}
		if got != want {
			t.Errorf("country %d links to %s, want %s", i, got, want)
		}
	}
	linkSimilarCountries(pages[:1])
}
