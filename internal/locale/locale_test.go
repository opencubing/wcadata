package locale

import "testing"

func TestPercentText(t *testing.T) {
	var turkish, french Locale
	turkish.Number.Decimal, turkish.Number.PercentFirst = ",", true
	french.Number.Decimal, french.Number.PercentSpace = ",", "\u202f"
	for _, c := range []struct {
		l          Locale
		text, want string
	}{
		{turkish, "12.5%", "%12,5"},
		{turkish, "+1.2% to 30%", "+%1,2 to %30"},
		{french, "12.5%", "12,5\u202f%"},
		{Locale{}, "12.5%", "12.5%"},
	} {
		if got := c.l.PercentText(c.text); got != c.want {
			t.Errorf("PercentText(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
