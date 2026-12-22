package web

import (
	"math"
	"testing"
)

func TestSquarify(t *testing.T) {
	for _, values := range [][]float64{{5}, {6, 6, 4, 3, 2, 2, 1}, {1000, 1, 1}, {3, 3, 3, 3}} {
		total := 0.0
		for _, v := range values {
			total += v
		}
		areas := squarify(values, 600, 400)
		if len(areas) != len(values) {
			t.Fatalf("%v: %d areas", values, len(areas))
		}
		for i, a := range areas {
			if want := values[i] / total * 600 * 400; math.Abs(a.width*a.height-want) > .01 {
				t.Errorf("%v: area %d is %.2f, want %.2f", values, i, a.width*a.height, want)
			}
			if a.x < -.01 || a.y < -.01 || a.x+a.width > 600.01 || a.y+a.height > 400.01 {
				t.Errorf("%v: area %d is outside: %+v", values, i, a)
			}
			for _, b := range areas[:i] {
				if a.x < b.x+b.width-.01 && b.x < a.x+a.width-.01 && a.y < b.y+b.height-.01 && b.y < a.y+a.height-.01 {
					t.Errorf("%v: %+v and %+v overlap", values, a, b)
				}
			}
		}
	}
}

func TestBlockTextsFit(t *testing.T) {
	c := blockChart("", "", []blockItem{{name: "Aland", text: "9,000", icon: "es", value: 9000}, {name: "Bland", text: "40", icon: "mx", value: 40}, {name: "Cland", text: "1", icon: "fr", value: 1}})
	if big := c.Blocks[0]; big.Name != "Aland" || big.Value != "9,000" || big.Icon != "es" {
		t.Errorf("the big block lacks its texts: %+v", big)
	}
	for _, b := range c.Blocks {
		if (b.Name != "" || b.Value != "") && (b.NameY > b.Y+b.Height || b.ValueY > b.Y+b.Height) {
			t.Errorf("text outside its block: %+v", b)
		}
	}
	if small := c.Blocks[2]; small.Name != "" || small.Value != "" || small.Label != "Cland" {
		t.Errorf("the smallest block should leave its texts to the tooltip: %+v", small)
	}
}
