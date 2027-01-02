package analysis

import (
	"slices"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// The yearly front pages draw the same charts for one year.
func AddFindings(sections []*Section, data *snapshot.Snapshot, byCompetition []uint32) error {
	countries, err := landingCountries(data, 0, landingAttendance(data, byCompetition, 0))
	if err != nil {
		return err
	}
	charts := slices.Concat(landingRecords(data, 0), landingFinals(data, 0), countries)
	for _, f := range []struct{ path, from, id, name string }{
		{"/events", "record-activity", "record-activity", "Records by event"},
		{"/events", "record-drought", "record-drought", "Longest-standing records"},
		{"/events", "record-improvement", "record-improvement", "Biggest record gains"},
		{"/events", "finals-leaders", "finals-leaders", "First-round leaders"},
		{"/events", "finals-dnf", "finals-dnf", "DNFs in finals"},
		{"/countries", "countries-visitors", "visitors", "International competitions"},
		{"/countries", "countries-elite-share", "elite-share", "3x3 elite by continent"},
	} {
		s := slices.IndexFunc(sections, func(s *Section) bool { return s.Path == f.path })
		c := slices.IndexFunc(charts, func(c *chart.Chart) bool { return c.ID == f.from })
		if s >= 0 && c >= 0 {
			sections[s].add(f.id, f.name, charts[c])
		}
	}
	return nil
}
