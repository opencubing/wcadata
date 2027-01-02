package analysis

import (
	"slices"
	"testing"
)

func TestFieldExperience(t *testing.T) {
	var results []testResult
	for p := range 100 {
		results = append(results, testResult{Competition: 0, Person: p, Single: 900}, testResult{Competition: 1, Person: p, Single: 900}, testResult{Competition: 2, Person: p, Single: 900})
	}
	for p := 100; p < 200; p++ {
		results = append(results, testResult{Competition: 2, Person: p, Single: 900}, testResult{Event: 1, Competition: 2, Person: p, Single: 900})
	}
	c := fieldExperience(buildSnapshot(200, []uint32{20150101, 20170101, 20200101}, results))
	if c == nil {
		t.Fatal("missing chart")
	}
	rows := map[string][]string{}
	for _, r := range c.Rows {
		rows[r[0]] = r[1:]
	}
	for year, want := range map[string][]string{
		"2015": {"100.0%", "0.0%", "0.0%", "0.0%", "0.0%", "100"},
		"2016": {"none", "none", "none", "none", "none", "none"},
		"2017": {"0.0%", "100.0%", "0.0%", "0.0%", "0.0%", "100"},
		"2020": {"50.0%", "0.0%", "0.0%", "50.0%", "0.0%", "200"},
	} {
		if !slices.Equal(rows[year], want) {
			t.Errorf("%s: got %v, want %v", year, rows[year], want)
		}
	}
}
