package analysis

import (
	"strings"
	"testing"
)

func TestFirstTimers(t *testing.T) {
	var dates []uint32
	var results []testResult
	newcomer := 10
	// The same ten people return every time, next to some new ones.
	hold := func(date uint32, competitions, newcomers int) {
		for range competitions {
			people := newcomers
			for p := range 10 {
				results = append(results, testResult{0, len(dates), p, 900, 0, 0}, testResult{1, len(dates), p, 900, 0, 0})
			}
			for range people {
				// Showing up counts even without a valid result.
				results = append(results, testResult{0, len(dates), newcomer, -1, 0, 0})
				newcomer++
			}
			dates = append(dates, date)
		}
	}
	hold(20190101, 19, 0)
	hold(20200101, 11, 10)
	hold(20200201, 9, 0)
	hold(20210101, 15, 0)
	hold(20210201, 5, 10)
	hold(20220101, 10, 0)
	hold(20220201, 10, 10)
	dates = append(dates, 20220301) // announced, without results
	s := buildSnapshot(newcomer, dates, results)
	checkCharts(t, s, map[string]string{
		"How many people at a competition are there for the first time?": "[[2020 50.0% 45.0% 20] [2021 0.0% 75.0% 20] [2022 25.0% 50.0% 20]]",
	})
	_, sizes := competitionAttendance(s)
	c := firstTimers(s, sizes)
	if !c.Columns[2].Faint || c.Columns[1].Faint {
		t.Error("only the unfinished year must be faint")
	}
	if !strings.Contains(c.Observation, "The highest share was 50.0%, in 2020.") {
		t.Errorf("observation: %s", c.Observation)
	}
}
