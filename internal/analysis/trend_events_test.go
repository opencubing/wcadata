package analysis

import (
	"strings"
	"testing"
)

func TestEventsPerCompetition(t *testing.T) {
	var dates []uint32
	var results []testResult
	hold := func(date uint32, competitions int, events ...int) {
		for range competitions {
			for _, e := range events {
				// Several people and rounds are still one event.
				results = append(results, testResult{e, len(dates), 0, 900, 0, 0}, testResult{e, len(dates), 1, -1, 0, 0}, testResult{e, len(dates), 0, 900, 0, 0})
			}
			dates = append(dates, date)
		}
	}
	hold(20190101, 19, 0)
	hold(20200101, 15, 0, 1, 2)
	hold(20200201, 5, 0)
	hold(20210101, 10, 0, 1)
	hold(20210201, 10, 2)
	hold(20220101, 20, 1)
	dates = append(dates, 20220201) // announced, without results
	s := buildSnapshot(2, dates, results)
	checkCharts(t, s, map[string]string{
		"How many events does a competition hold?": "[[2020 2.5 3 100.0% 20] [2021 1.5 1.5 100.0% 20] [2022 1.0 1 100.0% 20]]",
	})
	c := eventsPerCompetition(s)
	if !c.Columns[2].Faint || c.Columns[1].Faint {
		t.Error("only the unfinished year must be faint")
	}
	if !strings.Contains(c.Observation, "The highest average was 2.5, in 2020.") {
		t.Errorf("observation: %s", c.Observation)
	}
}
