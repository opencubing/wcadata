package analysis

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func podiumFinishers(data *snapshot.Snapshot, competitions []int) *chart.Chart {
	type finalist struct {
		person          uint32
		average, single int32
	}
	better := func(a, b finalist) int {
		return cmp.Or(cmp.Compare(a.average, b.average), cmp.Compare(a.single, b.single))
	}
	anyEvent, cube := make([]bool, len(data.PersonID)), make([]bool, len(data.PersonID))
	var finalists []finalist
	for e, event := range data.Events {
		bySingle := event.Format == "multi" || strings.HasSuffix(event.ID, "bf")
		from, to := data.EventResults(e)
		for start := from; start < to; {
			competition, end := data.ResultCompetition[start], start
			finalists = finalists[:0]
			for ; end < to && data.ResultCompetition[end] == competition; end++ {
				if data.ResultFlags[end]&snapshot.FinalRound == 0 || data.ResultSingle[end] <= 0 {
					continue
				}
				f := finalist{data.ResultPerson[end], data.ResultAverage[end], data.ResultSingle[end]}
				if bySingle || f.average <= 0 {
					f.average = math.MaxInt32 // after every valid average
				}
				finalists = append(finalists, f)
			}
			slices.SortFunc(finalists, better)
			for i, f := range finalists {
				if i >= podiumSize && better(f, finalists[podiumSize-1]) > 0 {
					break
				}
				anyEvent[f.person] = true
				cube[f.person] = cube[f.person] || event.ID == "333"
			}
			start = end
		}
	}
	type group struct {
		name                    string
		people, reached, inCube int
	}
	groups := make([]group, len(competitionGroups))
	var total group
	for p, n := range competitions {
		if n == 0 {
			continue
		}
		i := 0
		for i < len(competitionLimits) && n > competitionLimits[i] {
			i++
		}
		for _, g := range []*group{&groups[i], &total} {
			g.people++
			if anyEvent[p] {
				g.reached++
			}
			if cube[p] {
				g.inCube++
			}
		}
	}
	for i := range groups {
		groups[i].name = competitionGroups[i]
	}
	groups = slices.DeleteFunc(groups, func(g group) bool { return g.people < minSample })
	if len(groups) < 2 || total.reached == 0 {
		return nil
	}
	share := func(n, people int) string { return locale.Percent(100*float64(n)/float64(people), n) }
	return chart.Localized(func(l locale.Locale) *chart.Chart {
		var bars []chart.Bar
		for _, g := range groups {
			b := shareBar(g.name, g.reached, g.people)
			b.Text = l.PercentText(b.Text)
			b.Tip = []string{l.Text("%s of %s people", l.Count(g.reached), l.Count(g.people)), l.Text("%s in 3x3", l.PercentText(share(g.inCube, g.people)))}
			b.Row = append(b.Row, share(g.inCube, g.people))
			bars = append(bars, b)
		}
		c := percentChart("How many people ever reach a podium?",
			l.Text("Share of competitors who finished in the top three of a final at least once, in any event, by how many competitions they have attended. A place needs a valid result, and ties share it. Finals with three people or fewer count too, so a podium can be easier to reach in small events. Each group has at least %d people.", minSample),
			"green", bars)
		c.Head = l.Labels("Competitions", "Share with a podium", "People with a podium", "People", "Share with a 3x3 podium")
		chart.HorizontalColumns(c)
		for i, g := range groups {
			c.Rows[i][1] = share(g.reached, g.people)
		}
		c.Observation = l.Text("Overall, %s of %s competitors have reached a podium (%s). In 3x3 alone, it is %s.",
			l.Count(total.reached), l.Count(total.people), l.PercentText(share(total.reached, total.people)), l.PercentText(share(total.inCube, total.people)))
		return c
	})
}
