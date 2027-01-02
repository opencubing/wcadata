package analysis

import (
	"cmp"
	"slices"
	"sort"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type profileFact struct{ Name, Value string }

type profileStanding struct {
	Path, Icon, Name, Kind, Best, Share string
	Beaten                              float64
	Current                             bool

	share float64
}

// The first number of best is the single and the second is the average.
func (p *ProfileIndex) standings(id string, best [][2]int32, selected int, l locale.Locale) []profileStanding {
	var all []profileStanding
	for i, b := range best {
		e, kind := p.Data.Events[i], snapshot.Average
		if b[kind] == 0 {
			kind = snapshot.Single
		}
		results := p.world[i][kind]
		if b[kind] == 0 || len(results) < minSample {
			continue
		}
		n := sort.Search(len(results), func(j int) bool { return results[j] > b[kind] })
		share := 100 * float64(n) / float64(len(results))
		all = append(all, profileStanding{
			Path: ProfilePath + id + "/" + e.ID + "#event-view", Icon: e.ID, Name: e.Name, Kind: KindName(kind),
			Best: profileResult(l, e, kind, b[kind]), Share: l.PercentText(profileShare(n, len(results))),
			Beaten: chart.Round(100 - share), Current: i == selected, share: share,
		})
	}
	slices.SortStableFunc(all, func(a, b profileStanding) int { return cmp.Compare(a.share, b.share) })
	return all
}

func (p *ProfileIndex) career(rows []uint32, best [][2]int32, l locale.Locale) ([]profileFact, *chart.Chart) {
	if len(rows) == 0 {
		return nil, nil
	}
	data := p.Data
	competitions := make([]uint32, 0, len(rows))
	for _, r := range rows {
		competitions = append(competitions, data.ResultCompetition[r])
	}
	slices.Sort(competitions)
	competitions = slices.Compact(competitions)
	hosts := map[uint16]bool{}
	first := int(data.CompetitionDate[competitions[0]] / 10000)
	counts := make([]int, max(first, data.LastYear)-first+1)
	for _, c := range competitions {
		if host := data.CompetitionCountry[c]; isSingleCountry(data.Countries[host]) {
			hosts[host] = true
		}
		counts[int(data.CompetitionDate[c]/10000)-first]++
	}
	events := 0
	for _, b := range best {
		if b != [2]int32{} {
			events++
		}
	}
	facts := []profileFact{
		{l.Text("Competitions"), l.Count(len(competitions))},
		{l.Text("Countries visited"), l.Count(len(hosts))},
		{l.Text("Events"), l.Count(events)},
		{l.Text("First year competing"), strconv.Itoa(first)},
	}
	if len(counts) < 2 {
		return facts, nil
	}
	busiest := 0
	var bars []chart.Bar
	for i, n := range counts {
		if n > counts[busiest] {
			busiest = i
		}
		b := countBar(strconv.Itoa(first+i), n, l.Text("competitions"))
		b.Text = l.Count(n)
		bars = append(bars, b)
	}
	c := factBars("by-year", "How many competitions each year?",
		l.Text("Each competition with a result entry counts once, whatever the events.")+localUnfinishedYear(l, data), "blue",
		l.Labels("Year", "Competitions"), bars)
	c.Name = "years"
	c.Observation = l.Text("Busiest year: %d (competitions: %s).", first+busiest, l.Count(counts[busiest]))
	return facts, c
}
