package locale

import (
	"fmt"
	"strconv"
)

func Compact(n int) string {
	if n >= 10_000 {
		return strconv.FormatFloat(float64(n)/1000, 'f', -1, 64) + "K"
	}
	return FormatCount(n)
}

func FormatCount(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func Percent(share float64, count int) string {
	if count > 0 && share < 0.05 {
		return "<0.1%"
	}
	return fmt.Sprintf("%.1f%%", share)
}
