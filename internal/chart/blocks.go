package chart

import "math"

const (
	blocksHeight = 330
	blockGap     = 2
	blockPadding = 8
	blockIcon    = 18
	blockLine    = 15
)

// Block is a rectangle whose area is its share of the total. It has only the texts that fit.
type Block struct {
	X, Y, Width, Height  float64
	Label, Name, Value   string
	Icon                 string
	Color                string
	IconX, IconY         float64
	TextX, NameY, ValueY float64
}

type BlockItem struct {
	Name, Text, Icon, Color string
	Value                   float64
	Tip                     []string
}

func Blocks(title, note string, items []BlockItem) *Chart {
	c := New(title, note, "", rowsWidth, blocksHeight, 0, rowsWidth, 0, blocksHeight, 0, 0, len(items), nil)
	c.Wide, c.PlainTips, c.TipMain = true, true, 2
	values := make([]float64, len(items))
	for i, item := range items {
		values[i] = item.Value
	}
	for i, area := range squarify(values, rowsWidth, blocksHeight) {
		item := items[i]
		b := Block{X: Round(area.x + blockGap/2), Y: Round(area.y + blockGap/2), Width: Round(max(1, area.width-blockGap)), Height: Round(max(1, area.height-blockGap)),
			Label: item.Name, Color: item.Color}
		b.fit(item)
		c.Blocks = append(c.Blocks, b)
		c.Bands[i] = Band{X: b.X, Width: b.Width, Middle: Round(b.X + b.Width/2), HitY: b.Y, HitHeight: b.Height, LinkIcon: item.Icon, Focus: item.Icon == "", Text: item.Name + ": " + item.Text}
		c.SetTip(i, b.Y+b.Height/2, 0, append([]string{item.Name, item.Text}, item.Tip...)...)
	}
	return c
}

func (b *Block) fit(item BlockItem) {
	inside := func(text string) bool { return textWidth(text)*1.05+2*blockPadding <= b.Width }
	b.TextX = b.X + blockPadding
	y := b.Y + blockPadding
	bottom := b.Y + b.Height - blockPadding/2
	if item.Icon != "" {
		if b.Width < blockIcon+blockGap || b.Height < blockIcon+blockGap {
			return
		}
		b.Icon = item.Icon
		if !inside(item.Text) || b.Height < blockIcon+blockLine+2*blockPadding {
			b.IconX, b.IconY = Round(b.X+(b.Width-blockIcon)/2), Round(b.Y+(b.Height-blockIcon)/2)
			return
		}
		b.IconX, b.IconY = b.TextX, y
		y += blockIcon + 2
	}
	if inside(item.Name) && y+2*blockLine <= bottom {
		y += blockLine
		b.Name, b.NameY = item.Name, Round(y)
	}
	if inside(item.Text) && y+blockLine <= bottom {
		b.Value, b.ValueY = item.Text, Round(y+blockLine)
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
