package web

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestMenuPeople(t *testing.T) {
	data := snapshottest.Build(3, []uint32{20200101}, []snapshottest.Result{{Event: 0, Competition: 0, Person: 0, Single: 900, Average: 900, Flags: 0}})
	copy(data.PersonID[0][:], "2012PARK03")
	index, err := analysis.NewProfileIndex(data)
	if err != nil {
		t.Fatal(err)
	}
	// The other nine are not in this export, so they get no link.
	country := data.Countries[data.PersonCountry[0]]
	want := fmt.Sprint([]analysis.Link{{Path: "/level/person/2012PARK03", Text: data.PersonName.At(0), Icon: strings.ToLower(country.ISO2)}})
	if got := fmt.Sprint(index.MenuPeople().Links); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestMenuCountries(t *testing.T) {
	pages := []*analysis.CountryPage{
		{Section: analysis.Section{Path: "/countries/spain", Heading: "Spain", Icon: "es"}},
		{Section: analysis.Section{Path: "/countries/mexico", Heading: "Mexico", Icon: "mx"}},
		{Section: analysis.Section{Path: "/countries/china", Heading: "China", Icon: "cn"}},
	}
	want := fmt.Sprint([]analysis.Link{{Path: "/countries/china", Text: "China", Icon: "cn"}, {Path: "/countries/mexico", Text: "Mexico", Icon: "mx"}})
	if got := fmt.Sprint(menuCountries(pages).Links); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
