package raster

import (
	"fmt"
	"math"
	"strconv"
)

type Point struct{ X, Y float64 }

// Path is a list of outlines whose curves are already split into short lines.
type Path []outline

type outline struct {
	points []Point
	closed bool
}

// Matrix maps x, y to (a*x + c*y + e, b*x + d*y + f), as in SVG.
type Matrix struct{ A, B, C, D, E, F float64 }

func Scale(x, y float64) Matrix { return Matrix{A: x, D: y} }

func Translate(x, y float64) Matrix { return Matrix{A: 1, D: 1, E: x, F: y} }

func Rotate(degrees float64) Matrix {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return Matrix{A: cos, B: sin, C: -sin, D: cos}
}

// Then applies n after m.
func (m Matrix) Then(n Matrix) Matrix {
	return Matrix{
		A: n.A*m.A + n.C*m.B, B: n.B*m.A + n.D*m.B,
		C: n.A*m.C + n.C*m.D, D: n.B*m.C + n.D*m.D,
		E: n.A*m.E + n.C*m.F + n.E, F: n.B*m.E + n.D*m.F + n.F,
	}
}

func (m Matrix) apply(p Point) Point {
	return Point{m.A*p.X + m.C*p.Y + m.E, m.B*p.X + m.D*p.Y + m.F}
}

func (p Path) Transform(m Matrix) Path {
	moved := make(Path, len(p))
	for i, o := range p {
		points := make([]Point, len(o.points))
		for j, q := range o.points {
			points[j] = m.apply(q)
		}
		moved[i] = outline{points, o.closed}
	}
	return moved
}

func (p Path) Bounds() (low, high Point) {
	low, high = Point{math.Inf(1), math.Inf(1)}, Point{math.Inf(-1), math.Inf(-1)}
	for _, o := range p {
		for _, q := range o.points {
			low = Point{min(low.X, q.X), min(low.Y, q.Y)}
			high = Point{max(high.X, q.X), max(high.Y, q.Y)}
		}
	}
	return low, high
}

func Line(points ...Point) Path { return Path{{points: points}} }

func Ellipse(x, y, rx, ry float64) Path {
	const sides = 64
	points := make([]Point, sides)
	for i := range points {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / sides)
		points[i] = Point{x + rx*cos, y + ry*sin}
	}
	return Path{{points, true}}
}

func Rect(x, y, width, height, radius float64) Path {
	r := min(radius, width/2, height/2)
	if r <= 0 {
		return Path{{[]Point{{x, y}, {x + width, y}, {x + width, y + height}, {x, y + height}}, true}}
	}
	const steps = 8
	var points []Point
	for corner, center := range []Point{{x + width - r, y + height - r}, {x + r, y + height - r}, {x + r, y + r}, {x + width - r, y + r}} {
		for i := range steps + 1 {
			sin, cos := math.Sincos(math.Pi / 2 * (float64(corner) + float64(i)/steps))
			points = append(points, Point{center.X + r*cos, center.Y + r*sin})
		}
	}
	return Path{{points, true}}
}

const curveSteps = 12

// ParsePath reads the d attribute of an SVG path.
func ParsePath(d string) (Path, error) {
	var path Path
	var at, start, control Point
	var command, previous byte
	i := 0
	skip := func() {
		for i < len(d) && (d[i] == ' ' || d[i] == ',' || d[i] == '\n' || d[i] == '\t' || d[i] == '\r') {
			i++
		}
	}
	var failed error
	number := func() float64 {
		skip()
		from, dot, exponent := i, false, false
		for ; i < len(d); i++ {
			switch c := d[i]; {
			case c >= '0' && c <= '9':
			case (c == '-' || c == '+') && (i == from || d[i-1] == 'e'):
			case c == '.' && !dot && !exponent:
				dot = true
			case c == 'e' && !exponent && i > from:
				exponent = true
			default:
				goto done
			}
		}
	done:
		v, err := strconv.ParseFloat(d[from:i], 64)
		if err != nil && failed == nil {
			failed = fmt.Errorf("number at %d of path %.40q", from, d)
		}
		return v
	}
	// The two flags of an arc can be written without a space after them.
	flag := func() bool {
		skip()
		if i >= len(d) || d[i] != '0' && d[i] != '1' {
			if failed == nil {
				failed = fmt.Errorf("arc flag at %d of path %.40q", i, d)
			}
			return false
		}
		i++
		return d[i-1] == '1'
	}
	add := func(p Point) {
		if len(path) == 0 || path[len(path)-1].closed {
			path = append(path, outline{points: []Point{at}})
		}
		last := &path[len(path)-1]
		last.points = append(last.points, p)
		at = p
	}
	for {
		skip()
		if i >= len(d) || failed != nil {
			return path, failed
		}
		if c := d[i]; c|0x20 >= 'a' && c|0x20 <= 'z' {
			command = c
			i++
		} else if command == 0 || command|0x20 == 'z' {
			return nil, fmt.Errorf("path %.40q does not start with a command", d)
		}
		var origin Point
		if command >= 'a' {
			origin = at
		}
		point := func() Point {
			x := number()
			return Point{origin.X + x, origin.Y + number()}
		}
		kind := command &^ 0x20
		switch kind {
		case 'M':
			at = point()
			start = at
			path = append(path, outline{points: []Point{at}})
			command-- // more points after a move are lines
		case 'L':
			add(point())
		case 'H':
			add(Point{origin.X + number(), at.Y})
		case 'V':
			add(Point{at.X, origin.Y + number()})
		case 'Z':
			if len(path) > 0 {
				path[len(path)-1].closed = true
			}
			at = start
		case 'C', 'S':
			from, first := at, at
			if kind == 'C' {
				first = point()
			} else if previous == 'C' || previous == 'S' {
				first = Point{2*at.X - control.X, 2*at.Y - control.Y}
			}
			control = point()
			second, to := control, point()
			for step := 1; step <= curveSteps; step++ {
				t := float64(step) / curveSteps
				u := 1 - t
				a, b, c, e := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
				add(Point{a*from.X + b*first.X + c*second.X + e*to.X, a*from.Y + b*first.Y + c*second.Y + e*to.Y})
			}
		case 'Q', 'T':
			from := at
			switch {
			case kind == 'Q':
				control = point()
			case previous == 'Q' || previous == 'T':
				control = Point{2*at.X - control.X, 2*at.Y - control.Y}
			default:
				control = at
			}
			to := point()
			for step := 1; step <= curveSteps; step++ {
				t := float64(step) / curveSteps
				u := 1 - t
				add(Point{u*u*from.X + 2*u*t*control.X + t*t*to.X, u*u*from.Y + 2*u*t*control.Y + t*t*to.Y})
			}
		case 'A':
			rx, ry, angle := number(), number(), number()
			large, sweep := flag(), flag()
			to := point()
			for _, p := range arc(at, to, math.Abs(rx), math.Abs(ry), angle, large, sweep) {
				add(p)
			}
		default:
			return nil, fmt.Errorf("path command %q is not supported", command)
		}
		previous = kind
	}
}

// arc follows the conversion from endpoints to center in the SVG specification.
func arc(from, to Point, rx, ry, degrees float64, large, sweep bool) []Point {
	if rx == 0 || ry == 0 || from == to {
		return []Point{to}
	}
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	dx, dy := (from.X-to.X)/2, (from.Y-to.Y)/2
	x, y := cos*dx+sin*dy, cos*dy-sin*dx
	if grow := x*x/(rx*rx) + y*y/(ry*ry); grow > 1 {
		rx, ry = rx*math.Sqrt(grow), ry*math.Sqrt(grow)
	}
	k := math.Sqrt(max(0, (rx*rx*ry*ry-rx*rx*y*y-ry*ry*x*x)/(rx*rx*y*y+ry*ry*x*x)))
	if large == sweep {
		k = -k
	}
	cx, cy := k*rx*y/ry, -k*ry*x/rx
	first := math.Atan2((y-cy)/ry, (x-cx)/rx)
	turn := math.Atan2((-y-cy)/ry, (-x-cx)/rx) - first
	if sweep && turn < 0 {
		turn += 2 * math.Pi
	} else if !sweep && turn > 0 {
		turn -= 2 * math.Pi
	}
	steps := max(2, int(math.Ceil(math.Abs(turn)/(math.Pi/24))))
	points := make([]Point, steps)
	for i := range points {
		s, c := math.Sincos(first + turn*float64(i+1)/float64(steps))
		px, py := rx*c+cx, ry*s+cy
		points[i] = Point{cos*px - sin*py + (from.X+to.X)/2, sin*px + cos*py + (from.Y+to.Y)/2}
	}
	points[steps-1] = to
	return points
}
