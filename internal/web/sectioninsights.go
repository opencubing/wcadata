package web

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func debutInsights(data *snapshot.Snapshot, uses []eventUse) (events, followup, timing *chart) {
	debut, _ := careers(data)
	first := make([]uint32, len(debut))
	for p, c := range debut {
		if int(c) < len(data.CompetitionDate) {
			first[p] = data.CompetitionDate[c]
		}
	}
	followup, timing = debutFollowup(data, first)
	return debutEvents(data, uses, first), followup, timing
}

func debutEvents(data *snapshot.Snapshot, uses []eventUse, first []uint32) *chart {
	type debut struct {
		name, id string
		n, size  int
	}
	var entrants []debut
	seen := make([]int, len(first))
	for e, event := range data.Events {
		if uses[e].recent == 0 {
			continue
		}
		from, to := data.EventResults(e)
		atDebut, people := 0, 0
		for r := from; r < to; r++ {
			p := data.ResultPerson[r]
			if seen[p] == e+1 {
				continue
			}
			seen[p] = e + 1
			people++
			if data.CompetitionDate[data.ResultCompetition[r]] == first[p] {
				atDebut++
			}
		}
		if people >= minSample {
			entrants = append(entrants, debut{factEvent(event), event.ID, atDebut, people})
		}
	}
	if len(entrants) < 2 {
		return nil
	}
	return localizedChart(func(l locale) *chart {
		var bars []bar
		for _, e := range entrants {
			b := shareBar(l.text(e.name), e.n, e.size)
			b.Icon, b.Tip = e.id, []string{l.text("%s of %s", l.count(e.n), l.count(e.size))}
			bars = append(bars, b)
		}
		sortBars(bars)
		raw := make([]string, len(bars))
		for i := range bars {
			raw[i] = bars[i].Text
			bars[i].Text = l.percentText(bars[i].Text)
		}
		c := factBars("debut-events", "Which events do competitors enter on their first day?",
			l.text("For each active event, the share of its competitors who entered it on their first WCA competition start date. Each person counts once per event, even without a valid result. Events need at least 100 competitors."),
			"orange", l.labels("Event", "Share entering at debut", "Entered at debut", "Event competitors"), bars)
		c.IndexLabel = "Events at debut"
		firstBar, lastBar := bars[0], bars[len(bars)-1]
		c.Observation = l.text("%s of %s competitors entered it at debut, versus %s for %s. These are shares of each event's own competitors, not shares of all newcomers.",
			firstBar.Text, firstBar.Name, lastBar.Text, lastBar.Name)
		for i, share := range raw {
			c.Rows[i][1] = share
		}
		return c
	})
}

func debutFollowup(data *snapshot.Snapshot, first []uint32) (*chart, *chart) {
	const (
		followupDays = 90
		cohortYears  = 5
	)
	export := data.ExportDate.UTC()
	lastYear := export.Year() - 1
	firstYear := lastYear - cohortYears + 1
	deadlines := make(map[uint32]uint32)
	for _, date := range data.CompetitionDate {
		year := int(date / 10000)
		if year < firstYear || year > lastYear {
			continue
		}
		deadline := factDate(date).AddDate(0, 0, followupDays)
		if !deadline.After(export) {
			y, m, d := deadline.Date()
			deadlines[date] = uint32(y*10000 + int(m)*100 + d)
		}
	}
	valid, returned := make([]bool, len(first)), make([]uint32, len(first))
	for r, p := range data.ResultPerson {
		date := data.CompetitionDate[data.ResultCompetition[r]]
		if date == first[p] {
			valid[p] = valid[p] || data.ResultSingle[r] > 0
		} else if date <= deadlines[first[p]] && (returned[p] == 0 || date < returned[p]) {
			returned[p] = date
		}
	}
	var eligible, back [2]int
	var days [followupDays + 1]int
	for p, date := range first {
		if deadlines[date] == 0 {
			continue
		}
		i := 0
		if valid[p] {
			i = 1
		}
		eligible[i]++
		if returned[p] != 0 {
			back[i]++
			day := int(factDate(returned[p]).Sub(factDate(date)).Hours() / 24)
			days[day]++
		}
	}
	timing := returnTiming(days[:], eligible[0]+eligible[1], firstYear, lastYear)
	if min(eligible[0], eligible[1]) < minSample {
		return nil, timing
	}
	c := localizedChart(func(l locale) *chart {
		names := l.labels("No valid single", "Valid single")
		var bars []bar
		for i, name := range names {
			b := shareBar(name, back[i], eligible[i])
			b.Text = l.percentText(b.Text)
			b.Tip = []string{l.text("%s of %s", l.count(back[i]), l.count(eligible[i]))}
			bars = append(bars, b)
		}
		c := factBars("debut-return", "Do newcomers return after a debut without a valid single?",
			l.text("Share who competed again on a later date within %d days, grouped by whether they recorded a valid single in any event at debut. Includes first competition start dates in %d to %d with a full follow-up window.", followupDays, firstYear, lastYear), "green",
			l.labels("Debut outcome", "Returned within 90 days", "Returned", "Eligible newcomers"), bars)
		c.IndexLabel = "Return after debut"
		horizontalColumns(c)
		c.Observation = l.text("%s of newcomers without a valid single returned, versus %s of those with one. The comparison does not tell us why they returned.", bars[0].Text, bars[1].Text)
		for i, b := range bars {
			c.Rows[i][1] = percent(b.Value, back[i])
		}
		return c
	})
	return c, timing
}

func calendarBalance(data *snapshot.Snapshot, sizes []int) *chart {
	const (
		fullYears       = 3
		minCompetitions = 60
		busiestMonths   = 3
	)
	last := data.ExportDate.UTC().Year() - 1
	first := last - fullYears + 1
	if data.FirstYear > first || data.LastYear < last {
		return nil
	}
	months := make([][12]int, len(data.Countries))
	for c, host := range data.CompetitionCountry {
		date := data.CompetitionDate[c]
		year := int(date / 10000)
		if sizes[c] > 0 && year >= first && year <= last && isSingleCountry(data.Countries[host]) {
			months[host][date/100%100-1]++
		}
	}
	type hostSeason struct {
		country snapshot.Country
		busiest int
		total   int
	}
	var hosts []hostSeason
	for host, counts := range months {
		slices.Sort(counts[:])
		total, busiest := 0, 0
		for i, n := range counts {
			total += n
			if i >= len(counts)-busiestMonths {
				busiest += n
			}
		}
		if total >= minCompetitions {
			hosts = append(hosts, hostSeason{data.Countries[host], busiest, total})
		}
	}
	if len(hosts) < 2 {
		return nil
	}
	slices.SortStableFunc(hosts, func(a, b hostSeason) int { return descending(b.busiest*a.total, a.busiest*b.total) })
	hosts = hosts[:min(len(hosts), 10)]
	return localizedChart(func(l locale) *chart {
		var bars []bar
		for _, host := range hosts {
			b := shareBar(l.region(host.country.ISO2, host.country.Name), host.busiest, host.total)
			b.Text = l.percentText(b.Text)
			b.Icon, b.Tip = strings.ToLower(host.country.ISO2), []string{l.text("%s of %s", l.count(host.busiest), l.count(host.total))}
			bars = append(bars, b)
		}
		c := factBars("calendar-balance", "Where is the competition calendar most evenly spread?",
			l.text("Share of official competitions held in each country's three busiest calendar months, pooling %d to %d by competition start date. Lower means less concentrated. Shows the 10 least concentrated hosts with at least %d competitions.", first, last, minCompetitions), "blue",
			l.labels("Host country", "Share in busiest three months", "Competitions in busiest months", "Competitions"), bars)
		c.IndexLabel = "Calendar balance"
		c.Observation = l.text("In %s, the three busiest months accounted for just %s of competitions. An exactly even calendar would put 25%% in those months.", bars[0].Name, bars[0].Text)
		c.More = &link{Path: "/trends#months", Text: "See the global competition calendar"}
		for i, host := range hosts {
			c.Rows[i][1] = percent(bars[i].Value, host.busiest)
		}
		return c
	})
}

func isSingleCountry(c snapshot.Country) bool {
	return !strings.HasPrefix(c.Name, "Multiple Countries (")
}

func visitsPerPerson(data *snapshot.Snapshot, sizes []int) *chart {
	first, _ := chartYears(data)
	last := min(data.LastYear, data.ExportDate.UTC().Year()-1)
	if last <= first {
		return nil
	}
	names := yearNames(first, last-first+1)
	visits, people := make([]int, len(names)), make([]int, len(names))
	for c, n := range sizes {
		if y := int(data.CompetitionDate[c]/10000) - first; y >= 0 && y < len(names) {
			visits[y] += n
		}
	}
	for _, competed := range peopleByYear(data, 0, len(data.ResultPerson), first) {
		addYears(people, competed&((uint64(1)<<len(names))-1))
	}
	mean := newSeries("Visits per competitor", len(names))
	firstSample, lastSample := -1, -1
	for i, n := range people {
		if n >= minSample {
			mean.values[i] = float64(visits[i]) / float64(n)
			if firstSample < 0 {
				firstSample = i
			}
			lastSample = i
		}
	}
	if firstSample == lastSample {
		return nil
	}
	format := func(v float64) string { return fmt.Sprintf("%.2f", v) }
	return localizedChart(func(l locale) *chart {
		value := func(v float64) string { return l.decimal(format(v)) }
		unit := scale{text: value, axis: func(v float64) string { return l.decimal(strconv.FormatFloat(v, 'f', -1, 64)) }, step: axisStep}
		c := linesChart("Are active competitors entering more competitions?",
			l.text("Each complete year's competition visits divided by its distinct competitors. Each person counts once per competition, even without a valid result. Years need 100 competitors; the line breaks when data are insufficient."), "blue",
			names[firstSample:lastSample+1], []series{{l.text(mean.name), mean.values[firstSample : lastSample+1]}}, unit, analysisWidth, wideHeight, analysisWidth-170, false)
		c.ID = "visits-per-person"
		c.IndexLabel = "Visits per competitor"
		c.Head = l.labels("Year", "Mean visits", "Competitor visits", "Active competitors")
		for i := range c.Rows {
			y := i + firstSample
			c.Rows[i] = append(c.Rows[i], formatCount(visits[y]), formatCount(people[y]))
			if people[y] >= minSample {
				c.Rows[i][1] = format(mean.values[y])
				c.setTip(i, c.Top, 0, names[y], l.text("%s per competitor", value(mean.values[y])),
					l.text("%s visits", l.count(visits[y])), l.text("%s people", l.count(people[y])))
			} else if l.Tag != "en" {
				c.setTip(i, c.Top, 0, names[y], l.text("Not enough data"))
			}
		}
		c.localizeWideYears(first+firstSample, l)
		c.Observation = l.text("In %s, active competitors averaged %s visits, versus %s in %s.", names[lastSample], value(mean.values[lastSample]), value(mean.values[firstSample]), names[firstSample])
		return c
	})
}
