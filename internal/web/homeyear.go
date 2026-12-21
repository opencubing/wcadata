package web

import (
	"slices"
	"sort"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func yearResultRange(data *snapshot.Snapshot, event, year int) (int, int) {
	first, end := data.EventResults(event)
	if year == 0 {
		return first, end
	}
	startOf := func(y int) int {
		return first + sort.Search(end-first, func(i int) bool {
			return data.CompetitionDate[data.ResultCompetition[first+i]]/10000 >= uint32(y)
		})
	}
	return startOf(year), startOf(year + 1)
}

func (l locale) periodNote(data *snapshot.Snapshot, year int) string {
	if year == data.LastYear {
		return l.unfinishedYear(data)
	}
	return ""
}

func samplesFromResults(stored []int32) barrierSample {
	sample := sampleBarriers(len(stored), func(i int) int {
		return int(stored[i])
	}, func(limit int) int {
		n, _ := slices.BinarySearch(stored, int32(limit))
		return n
	})
	sample.subTen, _ = slices.BinarySearch(stored, int32(tenSeconds))
	return sample
}

type barrierSample struct {
	total, subTen int
	cuts          []barrierCut
}

type barrierCut struct{ limit, under int }

const tenSeconds = 1000 // centiseconds

func (l locale) subTenObservation(n, total int) string {
	return l.text("%s of %s competitors (%s) averaged under 10 seconds.",
		l.count(n), l.count(total), l.percentage(100*float64(n)/float64(total), n))
}

func sampleBarriers(total int, at, countUnder func(int) int) barrierSample {
	s := barrierSample{total: total}
	previous := 0
	for _, limit := range distributionLimits(func(p int) int { return at((total - 1) * p / 100) }) {
		n := countUnder(limit)
		if n > previous {
			s.cuts = append(s.cuts, barrierCut{limit, n})
			previous = n
		}
	}
	return s
}

func (l locale) distributionChart(event snapshot.Event, kind snapshot.Kind, sample barrierSample) *chart {
	var bars []bar
	var labels []string
	total := formatCount(sample.total)
	for _, cut := range sample.cuts {
		share := 100 * float64(cut.under) / float64(sample.total)
		count := formatCount(cut.under)
		bars = append(bars, bar{
			Name: l.text("Under %s", l.decimal(limitTime(cut.limit))), Value: share, Text: l.percentage(share, cut.under),
			Tip: []string{l.text("%s of %s competitors", l.count(cut.under), l.count(sample.total))}, Row: []string{count, total},
		})
		labels = append(labels, "<"+l.decimal(limitTime(cut.limit)))
	}
	note := l.text("Share of competitors whose best %s %s was strictly faster than each cutoff. The bars are cumulative, with closer cutoffs for faster times.",
		l.text(shortEvent(event)), l.text(kindName(kind)))
	c := percentChart("How many people are this fast?", note, "blue", bars)
	c.ID, c.Head = "barriers", l.labels("Threshold", "Share", "Under threshold", "Competitors")
	horizontalColumns(c)
	for i, label := range labels {
		c.Labels[i].Text = label
		c.Rows[i][0] = l.text("Under %s", limitTime(sample.cuts[i].limit))
		c.Rows[i][1] = percent(bars[i].Value, sample.cuts[i].under)
	}
	return c
}

// Use close thresholds for faster results and a few round milestones in the slower tail.
func distributionLimits(at func(int) int) []int {
	const maxFineLimits = 15
	fastest, fastBand := at(0), at(35)
	step := 100
	if at(50) < 1000 {
		step = 50
	}
	for (fastBand-fastest)/step >= maxFineLimits {
		step *= 2
	}
	next := func(v, step int) int { return (v/step + 1) * step }
	var limits []int
	for limit, end := next(fastest, step), next(fastBand, step); limit <= end; limit += step {
		limits = append(limits, limit)
	}
	for _, p := range []int{50, 75, 90, 97, 100} {
		limit := next(at(p), max(step, 100))
		if limit > limits[len(limits)-1] {
			limits = append(limits, limit)
		}
	}
	return limits
}
