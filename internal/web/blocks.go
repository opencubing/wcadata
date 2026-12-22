package web

import "math"

const (
	blocksHeight = 330
	blockGap     = 2
	blockPadding = 8
	blockIcon    = 18
	blockLine    = 15
)

// block is a rectangle whose area is its share of the total. It has only the texts that fit.
type block struct {
	X, Y, Width, Height  float64
	Label, Name, Value   string
	Icon                 string
	Color                string
	IconX, IconY         float64
	TextX, NameY, ValueY float64
}

type blockItem struct {
	name, text, icon, color string
	value                   float64
	tip                     []string
}

func blockChart(title, note string, items []blockItem) *chart {
	c := newSizedChart(title, note, "", rowsWidth, blocksHeight, 0, rowsWidth, 0, blocksHeight, 0, 0, len(items), nil)
	c.Wide, c.PlainTips, c.TipMain = true, true, 2
	values := make([]float64, len(items))
	for i, item := range items {
		values[i] = item.value
	}
	for i, area := range squarify(values, rowsWidth, blocksHeight) {
		item := items[i]
		b := block{X: round(area.x + blockGap/2), Y: round(area.y + blockGap/2), Width: round(max(1, area.width-blockGap)), Height: round(max(1, area.height-blockGap)),
			Label: item.name, Color: item.color}
		b.fit(item)
		c.Blocks = append(c.Blocks, b)
		c.Bands[i] = band{X: b.X, Width: b.Width, Middle: round(b.X + b.Width/2), HitY: b.Y, HitHeight: b.Height, LinkIcon: item.icon, Focus: item.icon == "", Text: item.name + ": " + item.text}
		c.setTip(i, b.Y+b.Height/2, 0, append([]string{item.name, item.text}, item.tip...)...)
	}
	return c
}

func (b *block) fit(item blockItem) {
	inside := func(text string) bool { return textWidth(text)*1.05+2*blockPadding <= b.Width }
	b.TextX = b.X + blockPadding
	y := b.Y + blockPadding
	bottom := b.Y + b.Height - blockPadding/2
	if item.icon != "" {
		if b.Width < blockIcon+blockGap || b.Height < blockIcon+blockGap {
			return
		}
		b.Icon = item.icon
		if !inside(item.text) || b.Height < blockIcon+blockLine+2*blockPadding {
			b.IconX, b.IconY = round(b.X+(b.Width-blockIcon)/2), round(b.Y+(b.Height-blockIcon)/2)
			return
		}
		b.IconX, b.IconY = b.TextX, y
		y += blockIcon + 2
	}
	if inside(item.name) && y+2*blockLine <= bottom {
		y += blockLine
		b.Name, b.NameY = item.name, round(y)
	}
	if inside(item.text) && y+blockLine <= bottom {
		b.Value, b.ValueY = item.text, round(y+blockLine)
	}
}

type area struct{ x, y, width, height float64 }

// squarify lays out areas proportional to the values, which come from largest to smallest, and
// keeps each one as close to a square as it can.
func squarify(values []float64, width, height float64) []area {
	total := 0.0
	for _, v := range values {
		total += v
	}
	areas, free := make([]area, 0, len(values)), area{width: width, height: height}
	unit := width * height / total
	for len(values) > 0 {
		side := min(free.width, free.height)
		n, sum, worst := 0, 0.0, math.Inf(1)
		for _, v := range values {
			next := sum + v*unit
			thickness := next / side
			ratio := max(values[0]*unit/(thickness*thickness), thickness*thickness/(v*unit))
			if ratio > worst {
				break
			}
			n, sum, worst = n+1, next, ratio
		}
		thickness, at := sum/side, 0.0
		for _, v := range values[:n] {
			length := v * unit / thickness
			if free.width >= free.height {
				areas = append(areas, area{free.x, free.y + at, thickness, length})
			} else {
				areas = append(areas, area{free.x + at, free.y, length, thickness})
			}
			at += length
		}
		if free.width >= free.height {
			free.x, free.width = free.x+thickness, free.width-thickness
		} else {
			free.y, free.height = free.y+thickness, free.height-thickness
		}
		values = values[n:]
	}
	return areas
}
