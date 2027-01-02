package sharecard

import (
	"os"
	"testing"
	"unicode"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

func testPainter() (*Painter, error) {
	icons, err := os.ReadFile("../web/static/icons/icons-7.svg")
	if err != nil {
		return nil, err
	}
	logo, err := os.ReadFile("../web/static/icons/brand-2.svg")
	if err != nil {
		return nil, err
	}
	return New("https://example.com", icons, logo)
}

func TestFontsCoverTranslations(t *testing.T) {
	locales, err := locale.Load()
	if err != nil {
		t.Fatal(err)
	}
	painter, err := testPainter()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range locales {
		f := painter.font(l, "inter-400", 20)
		missing := map[rune]bool{}
		for _, texts := range []map[string]string{l.Messages, l.Regions} {
			for _, text := range texts {
				for _, r := range text {
					// The Turkish arrow is in an observation, and the images have none.
					if unicode.IsGraphic(r) && r != '→' && !f.Has(string(r)) {
						missing[r] = true
					}
				}
			}
		}
		for r := range missing {
			t.Errorf("%s: no typeface for %q", l.Tag, r)
		}
		if f.Err() != nil {
			t.Error(f.Err())
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	painter, err := testPainter()
	if err != nil {
		b.Fatal(err)
	}
	c := chart.Columns("Speed", "Note", "blue", []string{"2024", "2025", "2026"}, []int{10, 20, 15}, "People")
	for b.Loop() {
		if _, err := painter.Draw(b.Context(), c, locale.Locale{Tag: "en"}, "March 4, 2022"); err != nil {
			b.Fatal(err)
		}
	}
}
