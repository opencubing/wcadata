package web

import (
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// People alternate between Asia and North America.
func TestContinents(t *testing.T) {
	var results []testResult
	for p := range 240 {
		average := 900
		if p%2 == 1 {
			average = 1200
		}
		results = append(results, testResult{0, 0, p, 800, average, 0})
		if p%2 == 0 || p < 220 {
			results = append(results, testResult{0, 1, p, 800, average - 100, 0})
		}
		if p%4 == 0 {
			results = append(results, testResult{1, 1, p, 900, -1, 0})
		}
	}
	s := sectionsSnapshot(240, []uint32{20210101, 20220101}, results)
	checkCharts(t, s, map[string]string{
		"How many people compete on each continent?":          "[[2021 120 120 240] [2022 120 110 230]]",
		"Where are competitions held?":                        "",
		"Which continents are growing?":                       "[[Asia +0.0% 120 120] [North America -8.3% 120 110]]",
		"Which continent has the fastest top 100?":            "[[2021 9.00 12.00] [2022 8.00 11.00]]",
		"How fast is a typical competitor on each continent?": "[[Asia 8.00 120 100.0%] [North America 11.00 120 0.0%]]",
		"Which events do people enter on each continent?":     "[[Asia 100.0% (120) 50.0% (60) 120] [North America 100.0% (120) 0.0% (0) 120]]",
		"Which continent keeps its competitors?":              "[[Asia 100.0% 120 120] [North America 91.7% 110 120]]",
	})

	s.Continents = append(s.Continents, snapshot.Continent{Name: "Multiple Continents"})
	s.Countries = append(s.Countries, snapshot.Country{ISO2: "XN", Name: "Multiple Countries (North America)", Continent: 1}, snapshot.Country{ISO2: "XW", Name: "Multiple Countries (World)", Continent: 2})
	s.CompetitionCountry[1] = 2
	checkCharts(t, s, map[string]string{"Where are competitions held?": "[[2021 1 0 1] [2022 0 1 1]]"})
	s.CompetitionCountry[1] = 3
	checkCharts(t, s, map[string]string{"Where are competitions held?": ""})
}

func TestContinentsWithFewPeople(t *testing.T) {
	var results []testResult
	for p := range 198 {
		results = append(results, testResult{0, 0, p, 800, 900, 0}, testResult{0, 1, p, 800, 900, 0})
	}
	checkCharts(t, sectionsSnapshot(198, []uint32{20210101, 20220101}, results), map[string]string{
		"Which continents are growing?":                       "",
		"Which continent has the fastest top 100?":            "",
		"How fast is a typical competitor on each continent?": "",
		"Which events do people enter on each continent?":     "",
		"Which continent keeps its competitors?":              "",
	})
}

func TestContinentLineColors(t *testing.T) {
	c := chart.SizedLines("", "", "mixed", yearNames(2020, 2), []chart.Series{{Name: "Asia", Values: []float64{1, 2}}, {Name: "Europe", Values: []float64{2, 3}}}, chart.PercentScale, chart.WideWidth, chart.WideHeight, false)
	c.ColorLines([]chart.Legend{{Color: "asia", Name: "Asia"}, {Color: "europe", Name: "Europe"}})
	if got := c.Lines[1].Color + " " + c.Bands[0].Points[1].Color + " " + strings.Join(c.Bands[0].TipGroups, ","); got != "europe europe ,asia,europe" {
		t.Errorf("got %s", got)
	}
}
