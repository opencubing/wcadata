// Package raster draws shapes, text and SVG symbols on an image.
package raster

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

type Canvas struct {
	Image   *image.RGBA
	shape   vector.Rasterizer
	scratch []Point
}

func NewCanvas(width, height int, background color.Color) *Canvas {
	c := &Canvas{Image: image.NewRGBA(image.Rect(0, 0, width, height))}
	draw.Draw(c.Image, c.Image.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	return c
}

func (c *Canvas) Fill(p Path, ink color.Color) {
	low, high := p.Bounds()
	c.draw(low, high, ink, func(polygon func([]Point)) {
		for _, o := range p {
			polygon(o.points)
		}
	})
}

// Stroke rounds the joins, and the ends too when round is set.
func (c *Canvas) Stroke(p Path, width float64, ink color.Color, round bool) {
	low, high := p.Bounds()
	half := width / 2
	low, high = Point{low.X - half, low.Y - half}, Point{high.X + half, high.Y + half}
	// Every piece turns the same way, so where two of them overlap they do not cancel out.
	c.draw(low, high, ink, func(polygon func([]Point)) {
		for _, o := range p {
			points := o.points
			if o.closed && len(points) > 1 {
				points = append(points[:len(points):len(points)], points[0])
			}
			for i, b := range points {
				if inside := i > 0 && i < len(points)-1; (inside || round || o.closed) && width > 1.5 {
					polygon(Ellipse(b.X, b.Y, half, half)[0].points)
				}
				if i == 0 {
					continue
				}
				a := points[i-1]
				length := math.Hypot(b.X-a.X, b.Y-a.Y)
				if length == 0 {
					continue
				}
				x, y := (b.X-a.X)/length*half, (b.Y-a.Y)/length*half
				c.scratch = append(c.scratch[:0], Point{a.X + y, a.Y - x}, Point{b.X + y, b.Y - x}, Point{b.X - y, b.Y + x}, Point{a.X - y, a.Y + x})
				polygon(c.scratch)
			}
		}
	})
}

func (c *Canvas) draw(low, high Point, ink color.Color, trace func(polygon func([]Point))) {
	if !(low.X <= high.X) {
		return
	}
	area := image.Rect(int(math.Floor(low.X)), int(math.Floor(low.Y)), int(math.Ceil(high.X))+1, int(math.Ceil(high.Y))+1).Intersect(c.Image.Bounds())
	if area.Empty() {
		return
	}
	c.shape.Reset(area.Dx(), area.Dy())
	x, y := float64(area.Min.X), float64(area.Min.Y)
	trace(func(points []Point) {
		for i, p := range points {
			if i == 0 {
				c.shape.MoveTo(float32(p.X-x), float32(p.Y-y))
			} else {
				c.shape.LineTo(float32(p.X-x), float32(p.Y-y))
			}
		}
		c.shape.ClosePath()
	})
	c.shape.Draw(c.Image, area, image.NewUniform(ink), image.Point{})
}

// Text writes with the baseline at y and returns where the text ends.
func (c *Canvas) Text(f *Font, x, y float64, ink color.Color, text string) float64 {
	pen := font.Drawer{Dst: c.Image, Src: image.NewUniform(ink), Dot: fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6(y * 64)}}
	f.runs(text, func(face font.Face, run string) {
		pen.Face = face
		pen.DrawString(run)
	})
	return float64(pen.Dot.X) / 64
}

func (c *Canvas) Symbol(s *Symbol, x, y, size float64) {
	m := Translate(-s.x, -s.y).Then(Scale(size/s.width, size/s.height)).Then(Translate(x, y))
	for _, shape := range s.shapes {
		path := shape.path.Transform(m)
		if shape.fill != nil {
			c.Fill(path, shape.fill)
		}
		if shape.stroke != nil {
			c.Stroke(path, shape.strokeWidth*size/s.width, shape.stroke, shape.round)
		}
	}
}
