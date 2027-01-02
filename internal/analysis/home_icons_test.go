package analysis

import (
	"testing"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestLandingIcons(t *testing.T) {
	first, final := snapshot.FirstRound, snapshot.FinalRound
	results := crowd(100, 2, []testResult{
		{0, 0, 0, 900, 1000, first}, {0, 0, 0, 800, 950, final | snapshot.SingleRecord},
		{0, 0, 1, 950, 1100, first}, {0, 0, 1, 900, 1050, final},
	})
	data := buildSnapshot(200, []uint32{20200101}, results)
	charts := append(landingRecords(data, 0), landingFinals(data, 0)...)
	speed, err := landingSpeed(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range append(charts, speed...) {
		LinkBars(c, map[string]string{"333": "/events/333"})
		for i, b := range c.Bands {
			if c.ID == "speed-thresholds" {
				continue
			}
			seen[c.ID] = true
			if b.Path != "/events/333" || b.Focus {
				t.Errorf("%s, %s: path %q, focus %v", c.ID, c.Rows[i][0], b.Path, b.Focus)
			}
		}
		for _, interval := range c.Intervals {
			if interval.Icon != "333" {
				t.Errorf("%s has the icon %q", c.ID, interval.Icon)
			}
		}
	}
	for _, id := range []string{"record-activity", "finals-pace", "finals-dnf", "speed-elite-gap", "speed-single-gap"} {
		if !seen[id] {
			t.Errorf("no chart %s", id)
		}
	}
}

func TestBarWithoutPageKeepsFocus(t *testing.T) {
	c := factBars("x", "Title", "", "blue", []string{"Event", "Value"}, []chart.Bar{{Name: "Magic", Icon: "magic", Value: 1, Text: "1"}})
	LinkBars(c, map[string]string{"333": "/events/333"})
	if !c.Bands[0].Focus {
		t.Error("a bar without a page cannot take the focus")
	}
}
