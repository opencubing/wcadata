package analysis

import (
	"fmt"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestFastestCountries(t *testing.T) {
	pages, err := BuildFastest(snapshottest.Countries())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][][]string{
		"/countries/fastest/333/single":   {{"Aland", "14.50", "10.00", "19.00", "12"}, {"Bland", "16.50", "12.00", "21.00", "10"}},
		"/countries/fastest/333/average":  {{"Aland", "1:05", "1:00", "1:09", "12"}, {"Bland", "1:35", "1:30", "1:39", "10"}},
		"/countries/fastest/333fm/single": {{"Aland", "24.5", "20", "29", "12"}, {"Bland", "24.5", "20", "29", "10"}},
	}
	if len(pages) != len(want) {
		t.Errorf("%d pages, want %d", len(pages), len(want))
	}
	for _, p := range pages {
		if got := fmt.Sprint(p.Chart.Rows); got != fmt.Sprint(want[p.Path]) {
			t.Errorf("%s:\n got %v\nwant %v", p.Path, got, want[p.Path])
		}
		if len(p.Events) != 2 {
			t.Errorf("%s links to %d events, want 2", p.Path, len(p.Events))
		}
	}
	// Moves have no averages, so the link from the average leads to the single.
	if got := pages[1].Events[1].Path; got != "/countries/fastest/333fm/single" {
		t.Errorf("link to %s", got)
	}
}
