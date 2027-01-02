package analysis

import (
	"fmt"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestWinningAverage(t *testing.T) {
	final := snapshot.FinalRound
	var dates []uint32
	var results []testResult
	hold := func(date uint32, finals int, averages ...int) {
		for range finals {
			competition := len(dates)
			dates = append(dates, date)
			for person, average := range averages {
				results = append(results, testResult{0, competition, person, 500, average, final})
			}
			// Faster, but not in the final.
			results = append(results, testResult{0, competition, 5, 500, 100, snapshot.FirstRound})
		}
	}
	hold(20190101, 20, 1200, 1000, 1400, 1600)
	hold(20200101, 19, 100, 100, 100)
	hold(20210101, 15, 900, -1, 950, 990)
	hold(20210201, 5, 800, 950, 970)
	hold(20210301, 5, 100, -1, 200) // too few valid averages
	hosts := len(dates)
	hold(20220101, 20, 700, 800, 900)
	hold(20220201, 21, 600, 650, 750)
	hold(20220301, 19, 100, 100, 100)

	s := buildSnapshot(6, dates, results)
	s.Countries = append(s.Countries, snapshot.Country{ISO2: "FR", Name: "Cland"})
	for c := range dates {
		host := uint16(0)
		if c >= hosts+20 {
			host = 1
		}
		if c >= hosts+41 {
			host = 2
		}
		s.CompetitionCountry[c] = host
	}

	c, err := winningAverage(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprint(c.Rows), "[[2019 10.00 14.00 20] [2020 none none 19] [2021 9.00 9.90 20] [2022 6.00 7.50 60]]"; got != want {
		t.Errorf("by year:\n got %s\nwant %s", got, want)
	}
	if got, want := fmt.Sprint(hardestCountries(s, 0).Rows), "[[Bland 6.00 7.50 21] [Aland 7.00 9.00 20]]"; got != want {
		t.Errorf("by country:\n got %s\nwant %s", got, want)
	}
	if c, err := winningAverage(s, 1); c != nil || err != nil {
		t.Errorf("an event without finals has a chart: %v, %v", c, err)
	}
}
