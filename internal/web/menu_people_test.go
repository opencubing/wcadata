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
	want := fmt.Sprint([]menuPerson{{"/level/person/2012PARK03", data.PersonName.At(0), strings.ToLower(country.ISO2)}})
	if got := fmt.Sprint(index.menuPeople()); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
