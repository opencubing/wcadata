package web

import (
	"bytes"
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const profileName = "Cubing Profile"
const profilePath = "/level/person/"

var wcaIDPattern = regexp.MustCompile(`^[0-9]{4}[A-Z]{4}[0-9]{2}$`)

type profileIndex struct {
	data        *snapshot.Snapshot
	start, rows []uint32
	world       [][2][]int32
	roster      competitionRoster
}

type profileCard struct{ ID, Name, Country string }

type profileView struct {
	Examples                            []profileCard
	Person                              *profileCard
	ID, Error, WCAURL                   string
	Event, Kind, Best, Standing, Detail string
	Events                              []link
	Position, Progress, Recent          *chart
	Encounters                          profileEncounters
	Directory                           *sharedDirectory
	Compare                             bool
}

type profileVisit struct {
	competition, date uint32
	result            int32
}

func (v profileVisit) dateText(layout string) string {
	return profileDate(v.date, layout)
}

func profileDate(d uint32, layout string) string {
	return time.Date(int(d/10000), time.Month(d/100%100), int(d%100), 0, 0, 0, 0, time.UTC).Format(layout)
}

func newProfileIndex(data *snapshot.Snapshot) (*profileIndex, error) {
	p := &profileIndex{data: data, start: make([]uint32, len(data.PersonID)+1), rows: make([]uint32, len(data.ResultPerson)), world: make([][2][]int32, len(data.Events))}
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
	for i, e := range data.Events {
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

func (p *profileIndex) find(id string) (int, bool) {
	return slices.BinarySearchFunc(p.data.PersonID, []byte(id), func(person snapshot.PersonID, id []byte) int {
		return bytes.Compare(person[:], id)
	})
}

func (p *profileIndex) person(i int) profileCard {
	return profileCard{string(p.data.PersonID[i][:]), p.data.PersonName.At(i), p.data.Countries[p.data.PersonCountry[i]].Name}
}

func (p *profileIndex) examples() []profileCard {
	var cards []profileCard
	for _, id := range []string{"2012PARK03", "2019WANY36", "2016KOLA02", "2009ZEMD01"} {
		if i, ok := p.find(id); ok {
			cards = append(cards, p.person(i))
		}
	}
	return cards
}

func (p *profileIndex) build(person int, eventID string) (*profileView, bool) {
	data := p.data
	card := p.person(person)
	view := &profileView{Person: &card, ID: card.ID, WCAURL: profile(data, person)}
	rows := p.rows[p.start[person]:p.start[person+1]]
	best := make([][2]int32, len(data.Events))
	event, selected := 0, -1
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
		view.Events = append(view.Events, link{
			Path: profilePath + card.ID + "/" + e.ID + "#event-view", Text: cmp.Or(shortNames[e.ID], shortEvent(e)),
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
		view.Event, view.Kind, view.Best = shortEvent(e), kindName(kind), profileResult(e, kind, value)
		view.Best = strings.ReplaceAll(view.Best, " seconds", " s")
		visits := p.visits(rows, selected, kind)
		view.Position, view.Standing, view.Detail = profilePosition(e, kind, value, p.world[selected][kind], card.Name)
		view.Progress = profileProgress(e, kind, value, visits)
		view.Recent = profileRecent(data, e, kind, value, visits)
		if view.Position == nil {
			view.Detail = "There is not enough comparable data for a worldwide distribution in this event and result type."
			if e.Format == "multi" {
				view.Detail = "This event uses points and time tiebreaks. The charts below focus on this competitor's own results."
			}
		}
	}
	for _, c := range present(view.Position, view.Progress, view.Recent) {
		c.CSVPath = "/chart-data" + profilePath + card.ID + "/" + c.Name + ".csv"
	}
	return view, true
}

func (p *profileIndex) visits(rows []uint32, event int, kind snapshot.Kind) []profileVisit {
	start, end := p.data.EventStart[event], p.data.EventStart[event+1]
	from, _ := slices.BinarySearch(rows, start)
	to, _ := slices.BinarySearch(rows, end)
	byCompetition := make(map[uint32]int32)
	values := p.data.Values(kind)
	for _, r := range rows[from:to] {
		if v := values[r]; v > 0 {
			c := p.data.ResultCompetition[r]
			byCompetition[c] = bestResult(byCompetition[c], v)
		}
	}
	visits := make([]profileVisit, 0, len(byCompetition))
	for c, v := range byCompetition {
		visits = append(visits, profileVisit{c, p.data.CompetitionDate[c], v})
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

func profileResult(e snapshot.Event, kind snapshot.Kind, v int32) string {
	if v == 0 {
		return "-"
	}
	if e.Format == "multi" {
		solved, missed, seconds := multiResult(v)
		detail := fmt.Sprintf("%d/%d", solved, solved+missed)
		if seconds < 99_999 {
			detail += " in " + clock(float64(seconds))
		}
		return detail
	}
	if e.Format == "time" && v >= 6000 {
		return fmt.Sprintf("%d:%02d.%02d", v/6000, v/100%60, v%100)
	}
	s := scaleOf(e, kind, float64(v))
	return s.text(s.value(float64(v))) + " " + s.name
}

func multiResult(v int32) (solved, missed, seconds int32) {
	if v >= 1_000_000_000 {
		solved = 99 - v/10_000_000%100
		return solved, v/100_000%100 - solved, v % 100_000
	}
	missed = v % 100
	return 99 - v/10_000_000 + missed, missed, v / 100 % 100_000
}

func cleanWCAID(value string) string {
	if len(value) > 32 {
		return ""
	}
	id := strings.ToUpper(strings.TrimSpace(value))
	if wcaIDPattern.MatchString(id) {
		return id
	}
	return ""
}
