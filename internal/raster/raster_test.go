package raster

import (
	"image/color"
	"math"
	"os"
	"testing"
)

func TestParsePath(t *testing.T) {
	for _, test := range []struct {
		name, d   string
		low, high Point
	}{
		{"absolute lines", "M1 2L11 2V12H1Z", Point{1, 2}, Point{11, 12}},
		{"relative lines without spaces", "m1 2 10 0v10h-10z", Point{1, 2}, Point{11, 12}},
		{"signs and dots as separators", "M.5.5L10-4", Point{.5, -4}, Point{10, .5}},
		{"half circle", "M0 0A5 5 0 0 1 10 0", Point{0, -5}, Point{10, 0}},
		{"arc flags without spaces", "M0 0a5 5 0 0110 0", Point{0, -5}, Point{10, 0}},
		{"cubic curve", "M0 0C0 10 10 10 10 0", Point{0, 0}, Point{10, 7.5}},
		{"smooth quadratic curve", "M0 0Q5 10 10 0T20 0", Point{0, -5}, Point{20, 5}},
		{"relative point after closing", "M5 5h5v5zm1 1h1", Point{5, 5}, Point{10, 10}},
	} {
		t.Run(test.name, func(t *testing.T) {
			path, err := ParsePath(test.d)
			if err != nil {
				t.Fatal(err)
			}
			low, high := path.Bounds()
			for _, d := range []float64{low.X - test.low.X, low.Y - test.low.Y, high.X - test.high.X, high.Y - test.high.Y} {
				if math.Abs(d) > .05 {
					t.Fatalf("bounds %v %v, want %v %v", low, high, test.low, test.high)
				}
			}
		})
	}
	for _, d := range []string{"5 5", "M1", "M1 2X", "M0 0A5 5 0 2 1 9 9"} {
		if _, err := ParsePath(d); err == nil {
			t.Errorf("path %q must fail", d)
		}
	}
}

func FuzzParsePath(f *testing.F) {
	f.Add("M1 2c3 4 5 6 7 8zm1 1a1 1 0 011 1")
	f.Fuzz(func(t *testing.T, d string) { ParsePath(d) })
}

func TestOverlappingPiecesStaySolid(t *testing.T) {
	c := NewCanvas(20, 20, color.White)
	c.Stroke(Line(Point{4, 10}, Point{16, 10}, Point{4, 10}), 6, color.Black, true)
	if got := c.Image.RGBAAt(10, 10); got != (color.RGBA{A: 255}) {
		t.Errorf("a line that comes back over itself is %v, want black", got)
	}
	if got := c.Image.RGBAAt(10, 2); got.R != 255 {
		t.Errorf("outside of the line is %v, want white", got)
	}
}

func TestSiteIconsCanBeDrawn(t *testing.T) {
	svg, err := os.ReadFile("../web/static/icons/icons-7.svg")
	if err != nil {
		t.Fatal(err)
	}
	symbols, err := ParseSymbols(svg)
	if err != nil {
		t.Fatal(err)
	}
	for id, s := range symbols {
		c := NewCanvas(40, 40, color.White)
		c.Symbol(s, 0, 0, 40)
		blank := true
		for _, v := range c.Image.Pix {
			blank = blank && v == 255
		}
		if blank {
			t.Errorf("symbol %s is empty", id)
		}
	}
}
