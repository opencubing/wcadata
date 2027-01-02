package analysis

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type landingVisits struct {
	data                         *snapshot.Snapshot
	year, firstYear              int
	labels                       []string
	people, meets, hosts         []int
	visits, visitors, hostVisits []int
	sizes                        [][]int
	first, second                []uint32 // competition index plus one
}

func landingAttendance(data *snapshot.Snapshot, rows []uint32, year int) landingVisits {
	firstYear, labels := chartYears(data)
	if year != 0 {
		n := 12
		if year == data.ExportDate.UTC().Year() {
			n = int(data.ExportDate.UTC().Month())
		}
		labels = nil
		for i := range n {
			labels = append(labels, time.Month(i+1).String())
		}
	}
	a := landingVisits{data: data, year: year, firstYear: firstYear, labels: labels,
		people: make([]int, len(labels)), meets: make([]int, len(labels)), hosts: make([]int, len(labels)),
		visits: make([]int, len(data.PersonID)), visitors: make([]int, len(data.Countries)), hostVisits: make([]int, len(data.Countries)),
		sizes: make([][]int, len(data.Continents)), first: make([]uint32, len(data.PersonID)), second: make([]uint32, len(data.PersonID))}
	lastVisit, lastForeign := make([]uint32, len(data.PersonID)), make([]uint32, len(data.PersonID))
	lastKnown := make([]uint32, len(data.PersonID))
	lastBucket, lastHost := make([]int, len(data.PersonID)), make([]int, len(data.Countries))
	known := make([]bool, len(data.Countries))
	for i, country := range data.Countries {
		known[i] = isSingleCountry(country)
	}
	for start := 0; start < len(rows); {
		c := data.ResultCompetition[rows[start]]
		date := data.CompetitionDate[c]
		bucket := int(date/10000) - firstYear
		inPeriod := year == 0 || int(date/10000) == year
		if year != 0 {
			bucket = int(date/100%100) - 1
		}
		inHero := inPeriod && bucket >= 0 && bucket < len(labels)
		host := -1
		if int(c) < len(data.CompetitionCountry) && int(data.CompetitionCountry[c]) < len(known) && known[data.CompetitionCountry[c]] {
			host = int(data.CompetitionCountry[c])
		}
		end, size := start, 0
		for ; end < len(rows) && data.ResultCompetition[rows[end]] == c; end++ {
			r := rows[end]
			p := data.ResultPerson[r]
			if lastVisit[p] != c+1 {
				lastVisit[p] = c + 1
				if a.first[p] == 0 {
					a.first[p] = c + 1
				} else if a.second[p] == 0 {
					a.second[p] = c + 1
				}
				if inPeriod {
					a.visits[p]++
					size++
					if inHero && lastBucket[p] != bucket+1 {
						lastBucket[p] = bucket + 1
						a.people[bucket]++
					}
				}
			}
			if inPeriod && host >= 0 && known[data.ResultCountry[r]] {
				if lastKnown[p] != c+1 {
					lastKnown[p] = c + 1
					a.hostVisits[host]++
				}
				if int(data.ResultCountry[r]) != host && lastForeign[p] != c+1 {
					lastForeign[p] = c + 1
					a.visitors[host]++
				}
			}
		}
		if inHero {
			a.meets[bucket]++
			if host >= 0 && lastHost[host] != bucket+1 {
				lastHost[host] = bucket + 1
				a.hosts[bucket]++
			}
		}
		if inPeriod && host >= 0 {
			continent := data.Countries[host].Continent
			a.sizes[continent] = append(a.sizes[continent], size)
		}
		start = end
	}
	return a
}

func (a landingVisits) hero() []*chart.Chart {
	a.visits, a.first, a.second = nil, nil, nil // the charts stay in memory and do not need the list of everyone
	var cards []*chart.Chart
	for _, item := range []struct {
		id, title, note, color string
		values                 []int
	}{
		{"competitors", "Competitors", "Distinct competitors with a result entry, including those without a valid result.", "blue", a.people},
		{"competitions", "Competitions", "Official competitions with at least one result entry.", "green", a.meets},
		{"host-countries", "Host countries", "Distinct countries that hosted a competition with results.", "orange", a.hosts},
	} {
		if !slices.ContainsFunc(item.values, func(n int) bool { return n > 0 }) {
			continue
		}
		c := chart.Localized(func(l locale.Locale) *chart.Chart {
			note, unit := l.Text(item.note), "Year"
			if a.year == 0 {
				note += " " + l.Text("Modern WCA era, from 2003.") + localUnfinishedYear(l, a.data)
			} else {
				unit = "Month"
				note += " " + l.Text("By month in %d.", a.year) + periodNote(l, a.data, a.year)
			}
			names := l.Labels(a.labels...)
			c := chart.LocalColumns(l, item.title, note, item.color, names, item.values, l.Text(item.title))
			if item.id == "competitions" {
				c.More = &chart.Link{Path: "/people#competitions", Text: "Who has competed the most, all time?"}
				for i := range c.Bands {
					c.Bands[i].Focus = true
					c.Bands[i].Text = names[i] + ": " + l.Text("%s competitions", l.Count(item.values[i]))
				}
			}
			c.ID, c.Head[0] = item.id, l.Text(unit)
			if a.year == 0 {
				chart.LabelYears(c, a.firstYear)
			} else {
				for i := 0; i < len(a.labels); i += 2 {
					c.Labels = append(c.Labels, chart.Label{X: c.Bands[i].Middle, Y: c.Bottom + 16, Text: l.ShortMonth(a.labels[i])})
				}
			}
			if len(c.Columns) > 0 && (a.year == a.data.ExportDate.UTC().Year() || a.year == 0 && unfinishedYear(a.data) != "") {
				c.Columns[len(c.Columns)-1].Faint = true
			}
			return c
		})
		cards = append(cards, c)
	}
	return cards
}

func landingCountries(data *snapshot.Snapshot, year int, a landingVisits) ([]*chart.Chart, error) {
	var international, typical, representation []chart.Bar
	for i, total := range a.hostVisits {
		if total >= minSample {
			b := shareBar(data.Countries[i].Name, a.visitors[i], total)
			b.Icon = strings.ToLower(data.Countries[i].ISO2)
			international = append(international, b)
		}
	}
	for i, sizes := range a.sizes {
		if len(sizes) >= 10 {
			slices.Sort(sizes)
			middle := (float64(sizes[(len(sizes)-1)/2]) + float64(sizes[len(sizes)/2])) / 2
			typical = append(typical, chart.Bar{Name: data.Continents[i].Name, Value: middle, Text: fmt.Sprintf("%.1f", middle), Row: []string{locale.FormatCount(len(sizes))}})
		}
	}
	if cube := slices.IndexFunc(data.Events, func(e snapshot.Event) bool { return e.ID == "333" }); cube >= 0 {
		rank, err := data.Ranking(cube, snapshot.Average, year)
		if err != nil {
			return nil, err
		}
		entries, total := data.Page(rank, snapshot.Average, snapshot.Region{}, 0, 100)
		if total >= 100 {
			boundary := data.ResultAverage[entries[len(entries)-1].Result]
			all, top := make([]int, len(data.Continents)), make([]int, len(data.Continents))
			elite := 0
			for i, r := range rank.Result {
				if rank.WorldBest(i) {
					c := data.Countries[data.ResultCountry[r]].Continent
					all[c]++
					if data.ResultAverage[r] <= boundary {
						top[c]++
						elite++
					}
				}
			}
			for i, n := range all {
				if n == 0 {
					continue
				}
				base, leading := 100*float64(n)/float64(total), 100*float64(top[i])/float64(elite)
				representation = append(representation, signedBar(data.Continents[i].Name, leading-base, " pp", locale.Percent(leading, top[i]), locale.Percent(base, n), locale.FormatCount(top[i]), locale.FormatCount(n)))
			}
		}
	}
	elite := localizedFacts("countries-elite-share", "Where is the 3x3 elite more concentrated?",
		"Each continent's share of the fastest 100 3x3x3 averages minus its share of all competitors with a valid average, in percentage points. Ties at the cutoff are included. Competitors count for the continent they represented at their best result.", "blue",
		[]string{"Continent", "Difference", "Elite share", "All competitor share", "Elite competitors", "All competitors"}, leadingFacts(representation), nil,
		func(l locale.Locale, bars []chart.Bar) string {
			b := bars[0]
			return l.Text("%s accounts for %s of the fastest group and %s of all 3x3x3 competitors with a valid average.", b.Name, l.PercentText(b.Row[0]), l.PercentText(b.Row[1]))
		})
	travel := localizedFacts("countries-visitors", "Where are competitions most international?",
		"Share of competitor visits where the result shows a country different from the host country. Each person counts once per competition. Multi-country designations are excluded. Hosts need at least 100 eligible visits.", "green",
		[]string{"Host country", "Share representing another country", "Visiting entries", "Competitor visits"}, leadingFacts(international), displayShare,
		func(l locale.Locale, bars []chart.Bar) string {
			return l.Text("%s: %s of competitor visits were by people representing another country.", bars[0].Name, bars[0].Text)
		})
	size := localizedFacts("countries-size", "Where are typical competitions largest?",
		"Median number of competitors at a competition, grouped by the host continent. Each person counts once at that competition, including those without a valid result. At least 10 competitions per continent.", "orange",
		[]string{"Continent", "Median competitors", "Competitions"}, leadingFacts(typical), nil,
		func(l locale.Locale, bars []chart.Bar) string {
			return l.Text("The median was %s competitors in %s across %s competitions.", bars[0].Text, bars[0].Name, l.GroupedCount(bars[0].Row[0]))
		})
	if size != nil {
		size.More = &chart.Link{Path: "/trends#size", Text: "Explore competition size over time"}
	}
	return Present(elite, travel, size), nil
}
