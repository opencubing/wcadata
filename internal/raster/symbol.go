package raster

import (
	"bytes"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"image/color"
	"io"
	"strconv"
	"strings"
)

// Symbol is a drawing of an SVG file.
type Symbol struct {
	x, y, width, height float64
	shapes              []shape
}

type shape struct {
	path         Path
	fill, stroke color.Color
	strokeWidth  float64
	round        bool
}

type style struct {
	fill, stroke string
	width        float64
	round        bool
	transform    Matrix
}

// ParseSymbols reads the symbol elements of an SVG file by id. It knows the shapes and
// attributes that our own icons use, and fails on any other shape.
func ParseSymbols(svg []byte) (map[string]*Symbol, error) {
	symbols := make(map[string]*Symbol)
	var current *Symbol
	styles := []style{{fill: "#000", width: 1, transform: Scale(1, 1)}}
	reader := xml.NewDecoder(bytes.NewReader(svg))
	for {
		token, err := reader.Token()
		if errors.Is(err, io.EOF) {
			return symbols, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read symbols: %w", err)
		}
		switch t := token.(type) {
		case xml.EndElement:
			styles = styles[:len(styles)-1]
			if t.Name.Local == "symbol" {
				current = nil
			}
		case xml.StartElement:
			attributes := make(map[string]string, len(t.Attr))
			for _, a := range t.Attr {
				attributes[a.Name.Local] = a.Value
			}
			s, err := styles[len(styles)-1].with(attributes)
			if err != nil {
				return nil, err
			}
			styles = append(styles, s)
			if t.Name.Local == "symbol" {
				current = &Symbol{}
				if _, err := fmt.Sscan(attributes["viewBox"], &current.x, &current.y, &current.width, &current.height); err != nil {
					return nil, fmt.Errorf("view box of symbol %s: %w", attributes["id"], err)
				}
				symbols[attributes["id"]] = current
				continue
			}
			if current == nil || t.Name.Local == "g" {
				continue
			}
			path, err := shapePath(t.Name.Local, attributes)
			if err != nil {
				return nil, err
			}
			drawn := shape{path: path.Transform(s.transform), strokeWidth: s.width, round: s.round}
			if drawn.fill, err = parseColor(s.fill); err != nil {
				return nil, err
			}
			if drawn.stroke, err = parseColor(s.stroke); err != nil {
				return nil, err
			}
			current.shapes = append(current.shapes, drawn)
		}
	}
}

func shapePath(name string, attributes map[string]string) (Path, error) {
	n := func(key string) float64 {
		v, _ := strconv.ParseFloat(attributes[key], 64)
		return v
	}
	switch name {
	case "path":
		return ParsePath(attributes["d"])
	case "circle":
		return Ellipse(n("cx"), n("cy"), n("r"), n("r")), nil
	case "ellipse":
		return Ellipse(n("cx"), n("cy"), n("rx"), n("ry")), nil
	case "rect":
		return Rect(n("x"), n("y"), n("width"), n("height"), n("rx")), nil
	}
	return nil, fmt.Errorf("shape %q is not supported", name)
}

func (s style) with(attributes map[string]string) (style, error) {
	if v, ok := attributes["fill"]; ok {
		s.fill = v
	}
	if v, ok := attributes["stroke"]; ok {
		s.stroke = v
	}
	if v, ok := attributes["stroke-width"]; ok {
		s.width, _ = strconv.ParseFloat(v, 64)
	}
	if v, ok := attributes["stroke-linecap"]; ok {
		s.round = v == "round"
	}
	if v, ok := attributes["transform"]; ok {
		m, err := parseTransform(v)
		if err != nil {
			return s, err
		}
		s.transform = m.Then(s.transform)
	}
	return s, nil
}

func parseTransform(text string) (Matrix, error) {
	result := Scale(1, 1)
	for text = strings.TrimSpace(text); text != ""; text = strings.TrimSpace(text) {
		name, rest, ok := strings.Cut(text, "(")
		inside, after, closed := strings.Cut(rest, ")")
		if !ok || !closed {
			return result, fmt.Errorf("transform %q is not supported", text)
		}
		var v []float64
		for _, field := range strings.FieldsFunc(inside, func(r rune) bool { return r == ' ' || r == ',' }) {
			n, err := strconv.ParseFloat(field, 64)
			if err != nil {
				return result, fmt.Errorf("transform %q: %w", text, err)
			}
			v = append(v, n)
		}
		var m Matrix
		switch {
		case name == "translate" && len(v) == 1:
			m = Translate(v[0], 0)
		case name == "translate" && len(v) == 2:
			m = Translate(v[0], v[1])
		case name == "scale" && len(v) == 1:
			m = Scale(v[0], v[0])
		case name == "scale" && len(v) == 2:
			m = Scale(v[0], v[1])
		case name == "rotate" && len(v) == 1:
			m = Rotate(v[0])
		case name == "rotate" && len(v) == 3:
			m = Translate(-v[1], -v[2]).Then(Rotate(v[0])).Then(Translate(v[1], v[2]))
		default:
			return result, fmt.Errorf("transform %q is not supported", text)
		}
		result = m.Then(result)
		text = after
	}
	return result, nil
}

func parseColor(text string) (color.Color, error) {
	if text == "" || text == "none" {
		return nil, nil
	}
	digits, ok := strings.CutPrefix(text, "#")
	if ok && len(digits) == 3 {
		digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
	}
	b, err := hex.DecodeString(digits)
	if !ok || err != nil || len(b) != 3 {
		return nil, fmt.Errorf("color %q is not supported", text)
	}
	return color.RGBA{b[0], b[1], b[2], 255}, nil
}

// MustHex reads a color written in the code, such as #a6192e.
func MustHex(text string) color.RGBA {
	c, err := parseColor(text)
	if err != nil || c == nil {
		panic(fmt.Sprintf("color %q: %v", text, err))
	}
	return c.(color.RGBA)
}
