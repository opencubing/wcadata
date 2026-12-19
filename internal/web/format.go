package web

import (
	"fmt"
	"strconv"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// formatValue writes a positive result value for people. The format is the one
// of the event. Only multi-blind results have a detail, which is their time.
func formatValue(format string, kind snapshot.Kind, value int) (text, detail string) {
	switch format {
	case "number":
		if kind == snapshot.Average { // stored times 100
			return fmt.Sprintf("%d.%02d", value/100, value%100), ""
		}
		return strconv.Itoa(value), ""
	case "multi":
		return formatMulti(value)
	}
	seconds, hundredths := value/100, value%100
	if seconds < 60 {
		return fmt.Sprintf("%d.%02d", seconds, hundredths), ""
	}
	return fmt.Sprintf("%s.%02d", clock(seconds), hundredths), ""
}

// formatMulti decodes a multi-blind result: cubes solved, attempted and time.
func formatMulti(value int) (cubes, time string) {
	var solved, attempted, seconds int
	if value >= 1_000_000_000 { // old encoding: 1SSAATTTTT
		solved = 99 - value/10_000_000%100
		attempted = value / 100_000 % 100
		seconds = value % 100_000
	} else { // 0DDTTTTTMM
		missed := value % 100
		solved = 99 - value/10_000_000 + missed
		attempted = solved + missed
		seconds = value / 100 % 100_000
	}
	const unknown = 99999
	if seconds != unknown {
		time = clock(seconds)
	}
	return fmt.Sprintf("%d/%d", solved, attempted), time
}

// clock writes seconds as m:ss or h:mm:ss.
func clock(seconds int) string {
	if seconds < 3600 {
		return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
	}
	return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}

// formatCount writes a number with thousands separators.
func formatCount(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
