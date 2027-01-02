package analysis

import (
	"cmp"
	"slices"
	"strconv"
	"sync"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

const (
	sharedPreviewSize = 12
	sharedPhoneSize   = 3 // profile.html hides the rest
	SharedPageSize    = 30
)

type competitionRoster struct {
	start, people []uint32
	scratch       *sync.Pool
}

func NewCompetitionRoster(data *snapshot.Snapshot, byCompetition []uint32, sizes []int) competitionRoster {
	personCount := len(data.PersonID)
	roster := competitionRoster{
		start: make([]uint32, len(sizes)+1),
		scratch: &sync.Pool{New: func() any {
			return &sharedScratch{tallies: make([]sharedTally, personCount)}
		}},
	}
	for i, n := range sizes {
		roster.start[i+1] = roster.start[i] + uint32(n)
	}
	roster.people = make([]uint32, 0, roster.start[len(sizes)])
	last := make([]uint32, len(data.PersonID))
	for _, r := range byCompetition {
		person, competition := data.ResultPerson[r], data.ResultCompetition[r]+1
		if last[person] != competition {
			last[person] = competition
			roster.people = append(roster.people, person)
		}
	}
	return roster
}

type profileEncounters struct {
	Total string
	Peers []profilePeer
	More  string
}

type sharedDirectory struct {
	profileEncounters
	First, Last, Previous, Next string
	Page, Pages                 int
}

type profilePeer struct {
	ProfileCard
	Count                 int
	Competition, LastDate string
}

type sharedEntry struct {
	person, latest uint32
	count          uint32
}

type sharedTally struct {
	latest, count uint32
}

type sharedScratch struct {
	tallies []sharedTally
	touched []uint32
}

func SharedPath(id string, page int) string {
	path := ProfilePath + id + "/shared"
	if page > 1 {
		path += "?page=" + strconv.Itoa(page)
	}
	return path
}

func (p *ProfileIndex) Encounters(person int, l locale.Locale) profileEncounters {
	entries, total := p.sharedEntries(person, false)
	out := p.encounterView(entries, total, l)
	if total > sharedPhoneSize {
		out.More = SharedPath(string(p.Data.PersonID[person][:]), 1)
	}
	return out
}

func (p *ProfileIndex) SharedPage(person, page int, l locale.Locale) (*sharedDirectory, bool) {
	entries, total := p.sharedEntries(person, true)
	pages := max(1, (total+SharedPageSize-1)/SharedPageSize)
	if page < 1 || page > pages {
		return nil, false
	}
	first := (page - 1) * SharedPageSize
	last := min(first+SharedPageSize, total)
	view := &sharedDirectory{
		profileEncounters: p.encounterView(entries[first:last], total, l),
		First:             l.Count(first + 1), Last: l.Count(last), Page: page, Pages: pages,
	}
	id := string(p.Data.PersonID[person][:])
	if page > 1 {
		view.Previous = SharedPath(id, page-1)
	}
	if page < pages {
		view.Next = SharedPath(id, page+1)
	}
	return view, true
}

func (p *ProfileIndex) sharedEntries(person int, full bool) ([]sharedEntry, int) {
	rows := p.rows[p.start[person]:p.start[person+1]]
	var competitions []uint32
	for _, r := range rows {
		competitions = append(competitions, p.Data.ResultCompetition[r])
	}
	dates := p.Data.CompetitionDate
	slices.SortFunc(competitions, func(a, b uint32) int {
		return cmp.Or(cmp.Compare(dates[b], dates[a]), cmp.Compare(b, a))
	})
	scratch := p.Roster.scratch.Get().(*sharedScratch)
	for _, c := range slices.Compact(competitions) {
		for _, other := range p.Roster.people[p.Roster.start[c]:p.Roster.start[c+1]] {
			tally := &scratch.tallies[other]
			if tally.count == 0 {
				scratch.touched = append(scratch.touched, other)
				tally.latest = c
			}
			tally.count++
		}
	}
	order := func(a, b sharedEntry) int {
		if a.count != b.count {
			return cmp.Compare(b.count, a.count)
		}
		if a.latest != b.latest {
			if byDate := cmp.Compare(dates[b.latest], dates[a.latest]); byDate != 0 {
				return byDate
			}
		}
		return cmp.Compare(a.person, b.person)
	}
	capacity := sharedPreviewSize
	if full {
		capacity = len(scratch.touched)
	}
	entries := make([]sharedEntry, 0, capacity)
	total := 0
	for _, other := range scratch.touched {
		tally := scratch.tallies[other]
		scratch.tallies[other] = sharedTally{}
		if other == uint32(person) || p.Data.PersonID[other] == (snapshot.PersonID{}) {
			continue
		}
		total++
		entry := sharedEntry{other, tally.latest, tally.count}
		if full {
			entries = append(entries, entry)
			continue
		}
		if len(entries) == sharedPreviewSize && entry.count < entries[sharedPreviewSize-1].count {
			continue
		}
		i, _ := slices.BinarySearchFunc(entries, entry, order)
		if i < sharedPreviewSize {
			if len(entries) < sharedPreviewSize {
				entries = append(entries, sharedEntry{})
			}
			copy(entries[i+1:], entries[i:])
			entries[i] = entry
		}
	}
	scratch.touched = scratch.touched[:0]
	p.Roster.scratch.Put(scratch)
	if full {
		slices.SortFunc(entries, order)
	}
	return entries, total
}

func (p *ProfileIndex) encounterView(entries []sharedEntry, total int, l locale.Locale) profileEncounters {
	out := profileEncounters{Total: l.Count(total), Peers: make([]profilePeer, 0, len(entries))}
	for _, entry := range entries {
		out.Peers = append(out.Peers, profilePeer{
			ProfileCard: p.Person(int(entry.person)), Count: int(entry.count),
			Competition: p.Data.CompetitionName.At(int(entry.latest)),
			LastDate:    localProfileDate(l, p.Data.CompetitionDate[entry.latest], "Jan 2006"),
		})
	}
	return out
}
