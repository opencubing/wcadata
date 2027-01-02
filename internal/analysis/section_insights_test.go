package analysis

import (
	"fmt"
	"testing"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot/snapshottest"
)

func TestCalendarBalance(t *testing.T) {
	var dates []uint32
	var hosts []uint16
	var sizes []int
	for year := 2022; year <= 2025; year++ {
		for month := 1; month <= 12; month++ {
			for day := 1; day <= 20; day++ {
				dates = append(dates, uint32(year*10000+month*100+day))
				if day <= 2 {
					hosts, sizes = append(hosts, 0), append(sizes, 20)
				} else if month <= 3 && day <= 10 {
					hosts, sizes = append(hosts, 1), append(sizes, 80)
				} else {
					hosts, sizes = append(hosts, 1), append(sizes, 0)
				}
			}
		}
	}
	s := snapshottest.Build(0, dates, nil)
	s.FirstYear, s.LastYear = 2022, 2025
	s.CompetitionCountry = hosts
	s.ExportDate = time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC)
	c := calendarBalance(s, sizes)
	if c == nil {
		t.Fatal("no calendar concentration chart")
	}
	if got := fmt.Sprint(c.Rows); got != "[[Aland 25.0% 18 72] [Bland 100.0% 72 72]]" {
		t.Errorf("calendar must count competitions, not people or unfinished months: %s", got)
	}
}
