package snapshot

// Region limits a ranking to a continent or a country. The zero value is the
// whole world.
type Region struct {
	scope regionScope
	index int
}

type regionScope int

const (
	world regionScope = iota
	continent
	country
)

// InContinent returns the region of a continent, by index.
func InContinent(i int) Region { return Region{continent, i} }

// InCountry returns the region of a country, by index.
func InCountry(i int) Region { return Region{country, i} }

// Entry is a line of a ranking.
type Entry struct {
	Rank   int
	Result uint32
}

// Page returns up to limit entries of a ranking within a region, after the
// first offset ones, and how many entries the region has. Equal values share a
// rank, and the next one skips: 1, 2, 2, 4.
func (s *Snapshot) Page(r Ranking, kind Kind, region Region, offset, limit int) (entries []Entry, total int) {
	// An entry is in the region if its country is included and it does not have
	// the flag that excludes it.
	include := make([]bool, len(s.Countries))
	for i, c := range s.Countries {
		include[i] = region.scope == world ||
			region.scope == continent && c.Continent == region.index ||
			region.scope == country && i == region.index
	}
	var exclude uint16
	switch region.scope {
	case world:
		exclude = notWorldBest
	case continent:
		exclude = notContinentBest
	}
	matches := func(scope uint16) bool { return scope&exclude == 0 && include[scope&countryMask] }

	first := 0
	for i, scope := range r.scope {
		if !matches(scope) {
			continue
		}
		if total >= offset && len(entries) < limit {
			if len(entries) == 0 {
				first = i
			}
			entries = append(entries, Entry{Result: r.Result[i]})
		}
		total++
	}
	if len(entries) == 0 {
		return nil, total
	}

	// The first entry may be tied with some on the previous page.
	values := s.Values(kind)
	rank := offset + 1
	for i := first - 1; i >= 0 && values[r.Result[i]] == values[r.Result[first]]; i-- {
		if matches(r.scope[i]) {
			rank--
		}
	}
	for i := range entries {
		if i > 0 && values[entries[i].Result] != values[entries[i-1].Result] {
			rank = offset + i + 1
		}
		entries[i].Rank = rank
	}
	return entries, total
}
