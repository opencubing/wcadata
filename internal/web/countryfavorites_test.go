package web

import (
	"strings"
	"testing"
)

func TestCountryFavorites(t *testing.T) {
	// Even people are from Aland and odd ones from Bland, 500 of each.
	var results []testResult
	for p := range 1000 {
		results = append(results, testResult{0, 1, p, 900, 0, 0}, testResult{0, 2, p, 900, 0, 0})
		if p%2 == 0 && p < 600 {
			// Entering counts without a valid result.
			results = append(results, testResult{1, 1, p, -1, 0, 0})
		}
		if p%2 == 1 && p < 200 {
			results = append(results, testResult{2, 2, p, 900, 0, 0})
		}
		if p%2 == 1 {
			results = append(results, testResult{1, 0, p, 900, 0, 0})
		}
	}
	// The first competition is on the last day outside the period.
	s := sectionsSnapshot(1000, []uint32{20200615, 20200616, 20220101}, results)
	checkCharts(t, s, map[string]string{
		"Which event stands out in each country?": "[[Aland Small +30.0 60.0% 30.0% 500] [Bland Failed +10.0 20.0% 10.0% 500]]",
	})
	if c := countryFavorites(s); !strings.Contains(c.Observation, "Aland: 60.0% of its competitors entered Small, compared with 30.0% worldwide.") {
		t.Errorf("observation: %s", c.Observation)
	}
	if c := countryFavorites(sectionsSnapshot(998, []uint32{20220101, 20220101, 20220101}, crowd(499, 2, []testResult{{0, 0, 0, 900, 0, 0}, {1, 0, 1, 900, 0, 0}}))); c != nil {
		t.Error("a country with 499 competitors must not count")
	}
}
