package raster

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Family loads one typeface when it is first needed.
type Family func() (*sfnt.Font, error)

// Font writes each letter with the first family that has it. It is not safe for concurrent use.
type Font struct {
	size     float64
	families []Family
	faces    []font.Face
	fonts    []*sfnt.Font
	buffer   sfnt.Buffer
	err      error
}

func NewFont(size float64, families ...Family) *Font {
	return &Font{size: size, families: families}
}

// Err returns the first problem found while loading a family.
func (f *Font) Err() error { return f.err }

func (f *Font) family(r rune) int {
	for i := range f.families {
		if i == len(f.fonts) {
			typeface, err := f.families[i]()
			if err == nil {
				var face font.Face
				face, err = opentype.NewFace(typeface, &opentype.FaceOptions{Size: f.size, DPI: 72})
				f.fonts, f.faces = append(f.fonts, typeface), append(f.faces, face)
			}
			if err != nil {
				f.err = fmt.Errorf("load font: %w", err)
				return -1
			}
		}
		if glyph, err := f.fonts[i].GlyphIndex(&f.buffer, r); err == nil && glyph != 0 {
			return i
		}
	}
	return -1
}

// runs leaves out the letters that no family has.
func (f *Font) runs(text string, use func(font.Face, string)) {
	current := -1
	var run strings.Builder
	flush := func() {
		if run.Len() > 0 {
			use(f.faces[current], run.String())
			run.Reset()
		}
	}
	for _, r := range text {
		if unicode.IsSpace(r) {
			r = ' '
		}
		i := f.family(r)
		if i < 0 {
			continue
		}
		if i != current {
			flush()
			current = i
		}
		run.WriteRune(r)
	}
	flush()
}

func (f *Font) Has(text string) bool {
	for _, r := range text {
		if !unicode.IsSpace(r) && f.family(r) < 0 {
			return false
		}
	}
	return true
}

func (f *Font) Width(text string) float64 {
	var width fixed.Int26_6
	f.runs(text, func(face font.Face, run string) { width += font.MeasureString(face, run) })
	return float64(width) / 64
}

// Cut shortens a text to the width, with an ellipsis.
func (f *Font) Cut(text string, width float64) string {
	if f.Width(text) <= width {
		return text
	}
	letters := []rune(strings.TrimSuffix(text, "…"))
	for len(letters) > 1 {
		letters = letters[:len(letters)-1]
		if short := strings.TrimRight(string(letters), " ,(") + "…"; f.Width(short) <= width {
			return short
		}
	}
	return ""
}

// Wrap breaks a text at its spaces and hyphens, and between the letters of scripts that have none.
// What does not fit in the lines is cut.
func (f *Font) Wrap(text string, width float64, lines int) []string {
	var result []string
	line := ""
	pieces := split(text)
	for i, piece := range pieces {
		if line == "" || f.Width(strings.TrimSpace(line+piece)) <= width {
			line += piece
			continue
		}
		if len(result) == lines-1 {
			line += strings.Join(pieces[i:], "")
			break
		}
		result = append(result, f.Cut(strings.TrimSpace(line), width))
		line = piece
	}
	return append(result, f.Cut(strings.TrimSpace(line), width))
}

func split(text string) []string {
	var pieces []string
	from, previous := 0, rune(0)
	for i, r := range text {
		if i > 0 && breaks(previous, r) {
			pieces = append(pieces, text[from:i])
			from = i
		}
		previous = r
	}
	return append(pieces, text[from:])
}

func breaks(a, b rune) bool {
	switch {
	case a == ' ' || a == '-' && b != ' ':
		return true
	case unicode.IsPunct(b) || b == ' ' || unicode.In(a, unicode.Ps, unicode.Pi) || katakana(a) && katakana(b):
		return false
	}
	return ideographic(a) || ideographic(b)
}

// A word in katakana stays whole. Its long vowel mark belongs to no script.
func katakana(r rune) bool { return unicode.Is(unicode.Katakana, r) || r == 'ー' }

// Korean is written with spaces, so its words stay whole.
func ideographic(r rune) bool { return r >= 0x2e80 && !unicode.Is(unicode.Hangul, r) }
