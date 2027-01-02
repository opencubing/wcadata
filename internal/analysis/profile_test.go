package analysis

import (
	"slices"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

func TestYearlyStanding(t *testing.T) {
	var results []testResult
	// The first person is the 10th of 200 in one year and the best in the next, with others at the same time.
	for p := range 200 {
		first, second := 1000+p, 900+p
		if p == 0 {
			first, second = 1009, 901
		}
		results = append(results, testResult{Competition: 0, Person: p, Single: first, Average: first}, testResult{Competition: 1, Person: p, Single: second, Average: second})
	}
	data := buildSnapshot(200, []uint32{20200301, 20210301}, results)
	index, err := NewProfileIndex(data)
	if err != nil {
		t.Fatal(err)
	}
	view, ok := index.Build(0, "333", locale.Locale{Tag: "en"})
	if !ok || view.Yearly == nil {
		t.Fatal("missing chart")
	}
	want := [][]string{{"2020", "5.0%", "10", "200"}, {"2021", "1.0%", "2", "200"}}
	if !slices.EqualFunc(view.Yearly.Rows, want, slices.Equal) {
		t.Errorf("got %v, want %v", view.Yearly.Rows, want)
	}
}
