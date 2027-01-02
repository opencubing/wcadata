package analysis

import (
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestContinentPages(t *testing.T) {
	s := snapshottest.Continents()
	visits, sizes := competitionAttendance(s)
	pages, err := BuildContinentPages(s, EventUses(s), visits, sizes)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 || pages[0].Path != "/countries/asia" || pages[1].Path != "/countries/north-america" {
		t.Fatalf("%d pages", len(pages))
	}
	asia := pages[0]
	if want := "119 people from 3 countries have competed, 49.6% of the world. Its countries have held 2 competitions."; asia.Intro != want {
		t.Errorf("intro %q", asia.Intro)
	}
	check := func(p *ContinentPage, want map[string]string) {
		t.Helper()
		checkPage(t, &CountryPage{Section: p.Section}, want)
	}
	check(asia, map[string]string{
		"Growth":       "[[2021 119] [2022 3]]",
		"Competitions": "[[2021 1] [2022 1]]",
		"Who are its fastest people?": "[[P0 10.00 Aland] [P2 10.02 Cland] [P4 10.04 Dland] [P6 10.06 Aland] [P8 10.08 Cland] " +
			"[P10 10.10 Dland] [P12 10.12 Aland] [P14 10.14 Cland] [P16 10.16 Dland] [P18 10.18 Aland]]",
		"Which countries are the fastest?":                    "[[Aland 10.72 10.00 11.44 40] [Cland 10.74 10.02 11.46 40] [Dland 10.76 10.04 11.48 40]]",
		"How many competitors does each country have?":        "[[Cland 40 33.6%] [Dland 40 33.6%] [Aland 39 32.8%]]",
		"How close are its best results to the world's best?": "[[Cube 100.0% 10.00 seconds average P0 Aland 10.00 seconds] [Small 50.0% 10.00 seconds average P4, P6 Dland, Aland 5.00 seconds]]",
		"What do people compete in?":                          "[[Cube 100.0% 119 100.0%] [Small 2.5% 3 1.7%]]",
	})
	check(pages[1], map[string]string{
		"Competitions":                                        "",
		"Which countries are the fastest?":                    "",
		"How many competitors does each country have?":        "",
		"How close are its best results to the world's best?": "[[Small 100.0% 5.00 seconds average P1 Bland 5.00 seconds] [Cube 99.9% 10.01 seconds average P1 Bland 10.00 seconds]]",
	})
}
