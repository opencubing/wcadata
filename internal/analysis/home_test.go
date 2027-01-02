package analysis

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestHomeSummary(t *testing.T) {
	homes, err := BuildHomes(snapshottest.Small(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := homes["/"]
	if want := "151 official results of 151 people in 2 competitions"; !strings.Contains(h.Summary, want) {
		t.Errorf("no %q in %q", want, h.Summary)
	}
}

func TestCards(t *testing.T) {
	s := snapshottest.Small()
	speed, err := speedChart(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	level, err := levelChart(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		c    *chart.Chart
		want string
	}{
		{speed, "[[2020 9.00 10.09 10.75] [2021 none none none] [2022 none none none]]"},
		{level, "[[9 to 10 seconds 1] [10 to 11 seconds 149]]"},
		{growthChart(s, 0), "[[2020 150] [2021 0] [2022 0]]"},
		{growthChart(s, 1), "[[2022 1]]"},
	} {
		if got := fmt.Sprint(tt.c.Rows); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.c.Title, got, tt.want)
		}
	}
}
