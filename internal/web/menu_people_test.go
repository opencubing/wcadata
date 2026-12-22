package web

import (
	"fmt"
	"strings"
	"testing"
)

func TestMenuPeople(t *testing.T) {
	data := sectionsSnapshot(3, []uint32{20200101}, []testResult{{0, 0, 0, 900, 900, 0}})
	copy(data.PersonID[0][:], "2012PARK03")
	index, err := newProfileIndex(data)
	if err != nil {
		t.Fatal(err)
	}
	// The other nine are not in this export, so they get no link.
	country := data.Countries[data.PersonCountry[0]]
	want := fmt.Sprint([]link{{Path: "/level/person/2012PARK03", Text: data.PersonName.At(0), Icon: strings.ToLower(country.ISO2)}})
	if got := fmt.Sprint(index.menuPeople().Links); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestMenuCountries(t *testing.T) {
	pages := []*countryPage{
		{section: section{Path: "/countries/spain", Heading: "Spain", Icon: "es"}},
		{section: section{Path: "/countries/mexico", Heading: "Mexico", Icon: "mx"}},
		{section: section{Path: "/countries/china", Heading: "China", Icon: "cn"}},
	}
	want := fmt.Sprint([]link{{Path: "/countries/china", Text: "China", Icon: "cn"}, {Path: "/countries/mexico", Text: "Mexico", Icon: "mx"}})
	if got := fmt.Sprint(menuCountries(pages).Links); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
