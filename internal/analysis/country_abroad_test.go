package analysis

import (
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestCompetingAbroad(t *testing.T) {
	const (
		aland = iota
		bland
		many
		cland
	)
	var dates []uint32
	var hosts []uint16
	var results []testResult
	hold := func(date uint32, host uint16, competitions, alanders, blanders int) {
		for range competitions {
			add := func(person int) {
				// Two events are still one visit.
				results = append(results, testResult{0, len(dates), person, 900, 0, 0}, testResult{1, len(dates), person, -1, 0, 0})
			}
			for i := range alanders {
				add(2 * i)
			}
			for i := range blanders {
				add(2*i + 1)
			}
			dates, hosts = append(dates, date), append(hosts, host)
		}
	}
	hold(20200615, bland, 1, 90, 0) // the first day outside the period
	hold(20200616, aland, 10, 45, 10)
	hold(20210101, bland, 10, 15, 50)
	hold(20210601, many, 1, 90, 90)
	hold(20220101, cland, 1, 0, 50)
	s := buildSnapshot(200, dates, results)
	s.Countries = append(s.Countries, snapshot.Country{ISO2: "XA", Name: "Multiple Countries (Asia)"}, snapshot.Country{ISO2: "FR", Name: "Cland"})
	copy(s.CompetitionCountry, hosts)
	checkCharts(t, s, map[string]string{
		"Whose competitors travel abroad the most?": "[[Aland 25.0% 150 600 10] [Bland 23.1% 150 650 10]]",
	})
	_, sizes := competitionAttendance(s)
	if c := competingAbroad(s, sizes); !strings.Contains(c.Observation, "compared with 24.0% across all countries") {
		t.Errorf("observation: %s", c.Observation)
	}
	sizes[1] = 0
	if c := competingAbroad(s, sizes); c != nil {
		t.Error("a country with nine competitions at home must not count")
	}
}
