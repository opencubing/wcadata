package analysis

import (
	"bytes"
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func (p *ProfileIndex) MenuPeople() Group {
	people := Group{Name: "Competitor profiles"}
	for _, id := range []string{
		"2012PARK03", "2019WANY36", "2009ZEMD01", "2016KOLA02", "2023GENG02",
		"2021ZAJD03", "2017GARR05", "2014SEBA01", "2015BORR01", "2016CHAP04",
	} {
		if i, ok := p.Find(id); ok {
			c := p.Person(i)
			people.Links = append(people.Links, Link{Path: ProfilePath + c.ID, Text: locale.WithoutLocalName(c.Name), Icon: c.Flag()})
		}
	}
	return people
}

const ProfileName = "Cubing Profile"

const ProfilePath = "/level/person/"

var wcaIDPattern = regexp.MustCompile(`^[0-9]{4}[A-Z]{4}[0-9]{2}$`)

type ProfileIndex struct {
	Data        *snapshot.Snapshot
	start, rows []uint32
	world       [][2][]int32
	fields      [][2][]int // people with a result, by event, kind and year from the first
	Roster      competitionRoster
}

type ProfileCard struct{ ID, Name, Country, CountryCode string }

func (c ProfileCard) Flag() string { return strings.ToLower(c.CountryCode) }

type ProfileView struct {
	Examples                            []ProfileCard
	Person                              *ProfileCard
	ID, Error, WCAURL                   string
	Event, Kind, Best, Standing, Detail string
	Events                              []Link
	Position, Progress, Recent, Years   *chart.Chart
	Yearly, Grid                        *chart.Chart
	Facts                               []profileFact
	Standings                           []profileStanding
	Encounters                          profileEncounters
	Directory                           *sharedDirectory
	Compare                             bool
	Duel                                *Duel
}

type profileVisit struct {
	competition, date uint32
	result            int32
}

func (v profileVisit) dateText(layout string) string {
	return profileDate(v.date, layout)
}

func profileDate(d uint32, layout string) string {
	return factDate(d).Format(layout)
}

func localProfileDate(l locale.Locale, d uint32, layout string) string {
	if l.Tag == "en" {
		return profileDate(d, layout)
	}
	t := factDate(d)
	switch layout {
	case "Jan 2006":
		return l.Text("%s %d", l.Text(t.Month().String()), t.Year())
	case "Jan 2 '06":
		return l.Text("%s %d '%02d", l.ShortMonth(t.Month().String()), t.Day(), t.Year()%100)
	default:
		return l.Date(t)
	}
}

func NewProfileIndex(data *snapshot.Snapshot) (*ProfileIndex, error) {
	p := &ProfileIndex{Data: data, start: make([]uint32, len(data.PersonID)+1), rows: make([]uint32, len(data.ResultPerson)), world: make([][2][]int32, len(data.Events))}
	for _, person := range data.ResultPerson {
		p.start[person+1]++
	}
	for i := 1; i < len(p.start); i++ {
		p.start[i] += p.start[i-1]
	}
	next := slices.Clone(p.start[:len(data.PersonID)])
	for i, person := range data.ResultPerson {
		p.rows[next[person]] = uint32(i)
		next[person]++
	}
	p.fields = make([][2][]int, len(data.Events))
	for i, e := range data.Events {
		for k := range p.fields[i] {
			for year := data.FirstYear; year <= data.LastYear; year++ {
				r, err := data.Ranking(i, snapshot.Kind(k), year)
				if err != nil {
					return nil, err
				}
				p.fields[i][k] = append(p.fields[i][k], worldBests(r, len(r.Result)))
			}
		}
		if e.Format == "multi" {
			continue
		}
		for k := range p.world[i] {
			kind := snapshot.Kind(k)
			r, err := data.Ranking(i, kind, 0)
			if err != nil {
				return nil, err
			}
			p.world[i][k] = worldResults(data, r, kind)
		}
	}
	return p, nil
}

func (p *ProfileIndex) Find(id string) (int, bool) {
	return slices.BinarySearchFunc(p.Data.PersonID, []byte(id), func(person snapshot.PersonID, id []byte) int {
		return bytes.Compare(person[:], id)
	})
}

func (p *ProfileIndex) Person(i int) ProfileCard {
	country := p.Data.Countries[p.Data.PersonCountry[i]]
	return ProfileCard{string(p.Data.PersonID[i][:]), p.Data.PersonName.At(i), country.Name, country.ISO2}
}

func (p *ProfileIndex) Examples() []ProfileCard {
	var cards []ProfileCard
	for _, id := range []string{"2012PARK03", "2019WANY36", "2016KOLA02", "2009ZEMD01"} {
		if i, ok := p.Find(id); ok {
			cards = append(cards, p.Person(i))
		}
	}
	return cards
}

func (p *ProfileIndex) Build(person int, eventID string, l locale.Locale) (*ProfileView, bool) {
	data := p.Data
	card := p.Person(person)
	view := &ProfileView{Person: &card, ID: card.ID, WCAURL: profile(data, person)}
	rows := p.rows[p.start[person]:p.start[person+1]]
	best, selected := p.bests(rows), -1
	for i, b := range best {
		e := data.Events[i]
		if b != [2]int32{} && (e.ID == eventID || eventID == "" && (selected < 0 || e.ID == "333")) {
			selected = i
		}
	}
	if eventID != "" && selected < 0 {
		return nil, false
	}
	for i, b := range best {
		if b == [2]int32{} {
			continue
		}
		e := data.Events[i]
		view.Events = append(view.Events, Link{
			Path: ProfilePath + card.ID + "/" + e.ID + "#event-view", Text: cmp.Or(ShortNames[e.ID], ShortEvent(e)),
			Title: e.Name, Current: i == selected,
		})
	}
	if selected >= 0 {
		e := data.Events[selected]
		kind := snapshot.Average
		if best[selected][kind] == 0 {
			kind = snapshot.Single
		}
		value := best[selected][kind]
		view.Event, view.Kind, view.Best = ShortEvent(e), KindName(kind), profileResult(l, e, kind, value)
		if e.Format == "time" {
			view.Best = strings.ReplaceAll(view.Best, " "+l.Text("seconds"), " s")
		}
		visits := p.visits(rows, selected, kind)
		view.Position, view.Standing, view.Detail = profilePosition(e, kind, value, p.world[selected][kind], card.Name, l)
		view.Progress = profileProgress(e, kind, value, visits, l)
		view.Recent = profileRecent(data, e, kind, value, visits, l)
		view.Yearly = p.yearlyStanding(selected, kind, visits, l)
		if view.Position == nil {
			view.Detail = "There is not enough comparable data for a worldwide distribution in this event and result type."
			if e.Format == "multi" {
				view.Detail = "This event uses points and time tiebreaks. The charts below focus on this competitor's own results."
			}
		}
	}
	view.Facts, view.Years = p.career(rows, best, l)
	view.Grid = p.eventGrid(rows, l)
	view.Standings = p.standings(card.ID, best, selected, l)
	for _, c := range view.Charts() {
		c.Subject = chart.Subject{Icon: card.Flag(), Person: card.Name, Event: view.Event}
		if c == view.Years || c == view.Grid {
			c.Subject.Event = ""
		}
		c.CSVPath = CSVPath(l, "/chart-data"+ProfilePath+card.ID+"/"+c.Name+".csv")
	}
	return view, true
}

func (p *ProfileIndex) bests(rows []uint32) [][2]int32 {
	data := p.Data
	best := make([][2]int32, len(data.Events))
	event := 0
	for _, r := range rows {
		for r >= data.EventStart[event+1] {
			event++
		}
		for k, v := range [2]int32{data.ResultSingle[r], data.ResultAverage[r]} {
			if v > 0 {
				best[event][k] = bestResult(best[event][k], v)
			}
		}
	}
	return best
}

func (v *ProfileView) Charts() []*chart.Chart {
	return Present(v.Position, v.Progress, v.Recent, v.Yearly, v.Grid, v.Years)
}

func (p *ProfileIndex) visits(rows []uint32, event int, kind snapshot.Kind) []profileVisit {
	start, end := p.Data.EventStart[event], p.Data.EventStart[event+1]
	from, _ := slices.BinarySearch(rows, start)
	to, _ := slices.BinarySearch(rows, end)
	byCompetition := make(map[uint32]int32)
	values := p.Data.Values(kind)
	for _, r := range rows[from:to] {
		if v := values[r]; v > 0 {
			c := p.Data.ResultCompetition[r]
			byCompetition[c] = bestResult(byCompetition[c], v)
		}
	}
	visits := make([]profileVisit, 0, len(byCompetition))
	for c, v := range byCompetition {
		visits = append(visits, profileVisit{c, p.Data.CompetitionDate[c], v})
	}
	slices.SortFunc(visits, func(a, b profileVisit) int {
		return cmp.Or(cmp.Compare(a.date, b.date), cmp.Compare(a.competition, b.competition))
	})
	return visits
}

func bestResult(current, v int32) int32 {
	if current == 0 || v < current {
		return v
	}
	return current
}

func profileCSVResult(l locale.Locale, e snapshot.Event, kind snapshot.Kind, v int32) string {
	return formatProfileResult(l, e, kind, v, func(s string) string { return s })
}

func profileResult(l locale.Locale, e snapshot.Event, kind snapshot.Kind, v int32) string {
	return formatProfileResult(l, e, kind, v, l.Decimal)
}

func formatProfileResult(l locale.Locale, e snapshot.Event, kind snapshot.Kind, v int32, decimal func(string) string) string {
	if v == 0 {
		return "-"
	}
	if e.Format == "multi" {
		solved, missed, seconds := multiResult(v)
		detail := fmt.Sprintf("%d/%d", solved, solved+missed)
		if seconds < 99_999 {
			detail = l.Text("%s in %s", detail, decimal(chart.Clock(float64(seconds))))
		}
		return detail
	}
	if e.Format == "time" && v >= 6000 {
		return decimal(fmt.Sprintf("%d:%02d.%02d", v/6000, v/100%60, v%100))
	}
	s := scaleOf(e, kind, float64(v))
	return decimal(s.Text(s.Value(float64(v)))) + " " + l.Text(s.Name)
}

func multiResult(v int32) (solved, missed, seconds int32) {
	if v >= 1_000_000_000 {
		solved = 99 - v/10_000_000%100
		return solved, v/100_000%100 - solved, v % 100_000
	}
	missed = v % 100
	return 99 - v/10_000_000 + missed, missed, v / 100 % 100_000
}

func CleanWCAID(value string) string {
	if len(value) > 32 {
		return ""
	}
	id := strings.ToUpper(strings.TrimSpace(value))
	if wcaIDPattern.MatchString(id) {
		return id
	}
	return ""
}
