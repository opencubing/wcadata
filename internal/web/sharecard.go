package web

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"embed"
	"fmt"
	"image/color"
	"image/png"
	"io"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/raster"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

const (
	shareWidth   = 1200
	shareHeight  = 630
	shareMargin  = 56
	shareFooter  = 60
	shareIcon    = 40
	shareBars    = 10 // bars with a flag or an icon under them: more would be too small in a chat
	shareRows    = 8
	shareText    = 21
	shareSmall   = 18
	shareNumbers = 22
)

//go:embed sharefonts/*.ttf.gz
var shareFonts embed.FS

var (
	inkText    = raster.MustHex("#000")
	inkDim     = raster.MustHex("#5f5f5f")
	inkLine    = raster.MustHex("#e2e2e2")
	inkGrid    = raster.MustHex("#ebebeb")
	inkPaper   = raster.MustHex("#fff")
	inkBrand   = raster.MustHex("#a6192e")
	inkDefault = raster.MustHex("#2467d6")
)

// The same colors as the classes of page.html.
var shareColors = map[string]color.RGBA{
	"blue": inkDefault, "orange": raster.MustHex("#e2601c"), "green": raster.MustHex("#0a9358"),
	"asia": raster.MustHex("#e0a400"), "europe": inkDefault, "north-america": raster.MustHex("#d6263f"),
	"oceania": raster.MustHex("#12946b"), "south-america": raster.MustHex("#f080a8"), "africa": raster.MustHex("#222"), "world": raster.MustHex("#8a8a8a"),
	"rival-0": raster.MustHex("#123f8c"), "rival-1": raster.MustHex("#e2601c"),
	"first-time": raster.MustHex("#123f8c"), "returning": raster.MustHex("#76a5ee"),
	"tenure-0": raster.MustHex("#bcd4f8"), "tenure-1": raster.MustHex("#82adf0"), "tenure-2": inkDefault, "tenure-3": raster.MustHex("#123f8c"), "tenure-4": raster.MustHex("#0a1f47"),
	"line0": raster.MustHex("#123f8c"), "line1": inkDefault, "line2": raster.MustHex("#82adf0"),
}

var (
	shareHeat     = [5]color.RGBA{raster.MustHex("#fff5ec"), raster.MustHex("#ffdfc6"), raster.MustHex("#ffbf91"), raster.MustHex("#f99e64"), raster.MustHex("#e98042")}
	shareBlueHeat = [5]color.RGBA{raster.MustHex("#eff5fc"), raster.MustHex("#d9e8f9"), raster.MustHex("#b8d5f5"), raster.MustHex("#8eb9e9"), raster.MustHex("#659ddb")}
)

// sharePainter draws charts as the images that other sites show beside a link.
type sharePainter struct {
	icons    map[string]*raster.Symbol
	mark     raster.Path
	families map[string]raster.Family
	site     string

	turn chan struct{} // one image at a time, so that they never slow the pages down
}

func newSharePainter(site string) (*sharePainter, error) {
	icons, err := static.ReadFile("static/icons/icons-7.svg")
	if err != nil {
		return nil, err
	}
	symbols, err := raster.ParseSymbols(icons)
	if err != nil {
		return nil, fmt.Errorf("read icons: %w", err)
	}
	logo, err := static.ReadFile("static/icons/brand-2.svg")
	if err != nil {
		return nil, err
	}
	_, rest, _ := strings.Cut(string(logo), ` d="`)
	d, _, _ := strings.Cut(rest, `"`)
	mark, err := raster.ParsePath(d)
	if err != nil {
		return nil, fmt.Errorf("read logo: %w", err)
	}
	p := &sharePainter{icons: symbols, mark: mark, families: make(map[string]raster.Family), turn: make(chan struct{}, 1)}
	_, p.site, _ = strings.Cut(site, "://")
	for _, name := range []string{"inter-400", "inter-600", "newsreader-400", "noto-sans-sc", "noto-sans-tc", "noto-sans-jp", "noto-sans-kr"} {
		p.families[name] = sync.OnceValues(func() (*sfnt.Font, error) {
			compressed, err := shareFonts.ReadFile("sharefonts/" + name + ".ttf.gz")
			if err != nil {
				return nil, err
			}
			reader, err := gzip.NewReader(bytes.NewReader(compressed))
			if err != nil {
				return nil, err
			}
			body, err := io.ReadAll(reader)
			if err != nil {
				return nil, err
			}
			return opentype.Parse(body)
		})
	}
	return p, nil
}

// font falls back to the Asian typefaces, first to the one whose letters have the shapes of the language.
func (p *sharePainter) font(l locale.Locale, name string, size float64) *raster.Font {
	asian := []string{"noto-sans-sc", "noto-sans-jp", "noto-sans-kr", "noto-sans-tc"}
	first := map[string]string{"ja": "noto-sans-jp", "ko": "noto-sans-kr", "zh-TW": "noto-sans-tc"}[l.Tag]
	slices.SortStableFunc(asian, func(a, b string) int {
		switch first {
		case a:
			return -1
		case b:
			return 1
		}
		return 0
	})
	families := []raster.Family{p.families[name]}
	for _, other := range asian {
		families = append(families, p.families[other])
	}
	return raster.NewFont(size, families...)
}

// shareCard is one image while it is drawn.
type shareCard struct {
	*raster.Canvas
	painter *sharePainter
	chart   *chart.Chart
	locale  locale.Locale

	text, small, strong, numbers *raster.Font

	left, right, top, bottom float64 // the area of the plot and its labels
}

func (p *sharePainter) draw(ctx context.Context, c *chart.Chart, l locale.Locale, exportDate string) ([]byte, error) {
	select {
	case p.turn <- struct{}{}:
		defer func() { <-p.turn }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	card := &shareCard{
		Canvas: raster.NewCanvas(shareWidth, shareHeight, inkPaper), painter: p, chart: c, locale: l,
		text: p.font(l, "inter-400", shareText), small: p.font(l, "inter-400", shareSmall),
		strong: p.font(l, "inter-600", shareText), numbers: p.font(l, "inter-600", shareNumbers),
		left: shareMargin, right: shareWidth - shareMargin, bottom: shareHeight - shareFooter - 26,
	}
	card.header()
	card.footer(exportDate)
	switch {
	case len(c.Heat) > 0:
		card.heat()
	case len(c.Blocks) > 0:
		card.blocks()
	case len(c.Intervals) > 0:
		card.intervals()
	case len(c.Columns) > 0:
		card.columns()
	default:
		card.plot()
	}
	for _, f := range []*raster.Font{card.text, card.small, card.strong, card.numbers} {
		if f.Err() != nil {
			return nil, f.Err()
		}
	}
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	err := encoder.Encode(&buf, card.Image)
	return buf.Bytes(), err
}

func (s *shareCard) header() {
	y := 44.0
	name := s.chart.Subject.Person
	if name == "" && s.chart.Subject.Name != "" {
		name = s.locale.Region(s.chart.Subject.Icon, s.chart.Subject.Name)
	}
	if event := s.chart.Subject.Event; event != "" && name != "" {
		name += " · " + s.locale.Text(event)
	}
	if name != "" {
		x := s.left
		if s.icon(s.chart.Subject.Icon, x, y, shareIcon) {
			x += shareIcon + 14
		}
		subject := s.painter.font(s.locale, "inter-600", 27)
		s.Text(subject, x, y+30, inkText, subject.Cut(displayName(subject, name), s.right-x))
		y += shareIcon + 14
	}
	title := s.locale.Text(s.chart.Title)
	if s.chart.Kind != "" {
		title += " · " + s.locale.Text(s.chart.Kind)
	}
	face := "newsreader-400"
	// Newsreader has neither Cyrillic nor all the Vietnamese letters.
	latin := raster.NewFont(1, s.painter.families[face])
	if !latin.Has(title) {
		face = "inter-600"
	}
	size, lines := 50.0, 1
	big := s.painter.font(s.locale, face, size)
	if big.Width(title) > s.right-s.left {
		size, lines = 42, 2
		big = s.painter.font(s.locale, face, size)
	}
	for _, line := range big.Wrap(title, s.right-s.left, lines) {
		y += size * 1.1
		s.Text(big, s.left, y-size*.22, inkText, line)
	}
	// The titles of the small cards are too short to stand alone.
	if s.chart.Width == chart.CardWidth {
		y += 26
		s.Text(s.text, s.left, y-4, inkDim, s.text.Cut(s.locale.Text(s.chart.Note), s.right-s.left))
	}
	y += 14
	if len(s.chart.Legend) > 0 {
		x := s.left
		for _, item := range s.chart.Legend {
			name := s.locale.Text(item.Name)
			if x+26+s.small.Width(name) > s.right {
				break
			}
			s.Fill(raster.Rect(x, y+4, 16, 16, 3), s.color(item.Color))
			x = s.Text(s.small, x+24, y+18, inkText, name) + 26
		}
		y += 32
	}
	s.top = y
}

func (s *shareCard) footer(exportDate string) {
	top := float64(shareHeight - shareFooter)
	s.Fill(raster.Rect(0, top, shareWidth, shareFooter, 0), inkBrand)
	s.Fill(s.painter.mark.Transform(raster.Scale(.125, .125).Then(raster.Translate(shareMargin, top+14))), inkPaper)
	name := s.painter.font(s.locale, "newsreader-400", 29)
	x := s.Text(name, shareMargin+44, top+39, inkPaper, "WCA Analysis")
	x = s.Text(s.small, x+20, top+37, inkPaper, s.painter.site) + 30
	source := "World Cube Association · " + exportDate
	if width := s.small.Width(source); s.right-width > x {
		s.Text(s.small, s.right-width, top+37, inkPaper, source)
	}
}

func (s *shareCard) color(class string) color.RGBA {
	if ink, ok := shareColors[class]; ok {
		return ink
	}
	if ink, ok := shareColors[s.chart.Color]; ok {
		return ink
	}
	return inkDefault
}

// pale mixes a color with the white background.
func pale(ink color.RGBA, share float64) color.RGBA {
	mix := func(v uint8) uint8 { return uint8(math.Round(255 - (255-float64(v))*share)) }
	return color.RGBA{mix(ink.R), mix(ink.G), mix(ink.B), 255}
}

func (s *shareCard) icon(id string, x, y, size float64) bool {
	symbol := s.painter.icons[id]
	if symbol == nil {
		return false
	}
	s.Symbol(symbol, x, y, size)
	return true
}

// displayName leaves out the name in local letters, in parentheses, when there is no typeface for it.
func displayName(f *raster.Font, name string) string {
	if f.Has(name) {
		return name
	}
	return locale.WithoutLocalName(name)
}

func (s *shareCard) centered(f *raster.Font, middle, y float64, ink color.Color, text string) {
	width := f.Width(text)
	s.Text(f, max(4, min(middle-width/2, shareWidth-4-width)), y, ink, text)
}

func (s *shareCard) grid(y float64, zero bool) {
	ink := inkGrid
	if zero {
		ink = inkText
	}
	s.Fill(raster.Rect(s.left, math.Round(y)-1, s.right-s.left, 2, 0), ink)
}

// axisLabels writes the labels of the horizontal axis that fit without touching each other.
func (s *shareCard) axisLabels(at func(float64) float64, y float64) {
	write := func(f *raster.Font, ink color.Color) (complete bool) {
		end, complete := math.Inf(-1), true
		for _, item := range s.chart.Labels {
			x, width := at(item.X), f.Width(item.Text)
			if x < s.left-1 || x > s.right+1 {
				continue
			}
			if x-width/2 < end+6 {
				complete = false
				continue
			}
			if ink != nil {
				s.centered(f, x, y, ink, item.Text)
			}
			end = x + width/2
		}
		return complete
	}
	f := s.small
	if smaller := s.painter.font(s.locale, "inter-400", 15); !write(f, nil) && write(smaller, nil) {
		f = smaller
	}
	write(f, inkDim)
}

func (s *shareCard) axisName() {
	if s.chart.XName != "" {
		s.centered(s.small, (s.left+s.right)/2, s.bottom, inkDim, s.locale.Text(s.chart.XName))
		s.bottom -= 28
	}
}

func (s *shareCard) columns() {
	c := s.chart
	shown := len(c.Bands)
	pictures := slices.ContainsFunc(c.Bands, func(b chart.Band) bool { return b.Icon != "" })
	if pictures {
		shown = min(shown, shareBars)
	}
	slot := (s.right - s.left) / float64(shown)
	from := c.Bands[0].X
	scale := slot / c.Bands[0].Width
	at := func(x float64) float64 { return s.left + (x-from)*scale }

	s.axisName()
	if len(c.Names) > 0 {
		lines := 0
		names := make([][]string, shown)
		for i := range names {
			names[i] = s.small.Wrap(locale.WithoutLocalName(c.Rows[i][0]), slot-8, 3)
			lines = max(lines, len(names[i]))
		}
		s.bottom -= 23 * float64(lines)
		for i, name := range names {
			for j, line := range name {
				s.centered(s.small, at(c.Bands[i].Middle), s.bottom+23*float64(j+1)-3, inkText, line)
			}
		}
		s.bottom -= 6
	} else if len(c.Labels) > 0 {
		s.axisLabels(at, s.bottom)
		s.bottom -= 26
	}
	if pictures {
		size := min(shareIcon, slot*.8)
		s.bottom -= size + 8
		for _, b := range c.Bands[:shown] {
			s.icon(b.Icon, at(b.Middle)-size/2, s.bottom+8, size)
		}
	}

	paths := make([]raster.Path, len(c.Columns))
	ends := make([][2]float64, shown) // of all the parts of one bar
	for i := range ends {
		ends[i] = [2]float64{math.Inf(1), math.Inf(-1)}
	}
	highest, lowest, zero := c.Bottom, c.Top, c.Bottom
	for _, g := range c.Grid {
		if g.Zero {
			zero = g.Y
		}
	}
	slots := make([]int, len(c.Columns))
	for i, column := range c.Columns {
		path, err := raster.ParsePath(column.Path)
		if err != nil {
			continue
		}
		low, high := path.Bounds()
		slots[i] = slices.IndexFunc(c.Bands[:shown], func(b chart.Band) bool { m := (low.X + high.X) / 2; return m >= b.X && m < b.X+b.Width })
		if slots[i] < 0 {
			continue
		}
		paths[i] = path
		end := &ends[slots[i]]
		end[0], end[1] = min(end[0], low.Y), max(end[1], high.Y)
		highest, lowest = min(highest, low.Y), max(lowest, high.Y)
	}
	lowest = max(lowest, zero)
	top, bottom := s.top+34, s.bottom
	if lowest > zero {
		bottom -= 34
	}
	yAt := func(y float64) float64 { return top + (y-highest)/max(1, lowest-highest)*(bottom-top) }
	for _, g := range c.Grid {
		if y := yAt(g.Y); y >= s.top && !g.Zero {
			s.grid(y, false)
		}
	}
	for i, path := range paths {
		if path == nil {
			continue
		}
		ink := s.color(c.Columns[i].Color)
		if c.Columns[i].Faint {
			ink = pale(ink, .45)
		}
		m := raster.Translate(-from, -highest).Then(raster.Scale(scale, (bottom-top)/max(1, lowest-highest))).Then(raster.Translate(s.left, top))
		s.Fill(path.Transform(m), ink)
	}
	s.grid(yAt(zero), true)

	values := make([]string, shown)
	for _, v := range c.Values {
		if v.Slot < shown {
			values[v.Slot] = v.Text
		}
	}
	font := s.numbers
	fits := func(f *raster.Font) bool {
		return !slices.ContainsFunc(values, func(v string) bool { return f.Width(v) > slot-4 })
	}
	if !fits(font) {
		font = s.painter.font(s.locale, "inter-600", 16)
	}
	all := fits(font)
	tallest := 0
	for i := range ends {
		if ends[i][0] < ends[tallest][0] {
			tallest = i
		}
	}
	for i, value := range values {
		if value == "" || !all && i != tallest && i != shown-1 {
			continue
		}
		y := yAt(ends[i][0]) - 9
		if ends[i][1] > zero+.5 {
			y = yAt(ends[i][1]) + 25
		}
		s.centered(font, at(c.Bands[i].Middle), y, inkText, value)
	}
}

// plot draws lines and dots, which keep their two scales.
func (s *shareCard) plot() {
	c := s.chart
	s.axisName()
	bottom, top := s.bottom-30, s.top+22
	axis, ends := 0.0, 0.0
	for _, g := range c.Grid {
		axis = max(axis, s.small.Width(g.Text))
	}
	labels := make([]string, len(c.Lines))
	for i, line := range c.Lines {
		if c.Position == nil && line.Value != "" {
			labels[i] = line.Value
			if line.Label != "" {
				labels[i] += " " + line.Label
			}
			ends = max(ends, s.strong.Width(labels[i])+22)
		}
	}
	ends = min(ends, 380)
	if axis > 0 {
		s.left += axis + 14
	}
	s.right -= ends
	xAt := func(x float64) float64 { return s.left + (x-c.Left)/(c.Right-c.Left)*(s.right-s.left) }
	yAt := func(y float64) float64 { return top + (y-c.Top)/(c.Bottom-c.Top)*(bottom-top) }
	m := raster.Translate(-c.Left, -c.Top).Then(raster.Scale((s.right-s.left)/(c.Right-c.Left), (bottom-top)/(c.Bottom-c.Top))).Then(raster.Translate(s.left, top))
	if q := c.Quadrant; q != nil {
		s.Fill(raster.Rect(xAt(q.X), top, xAt(c.Right)-xAt(q.X), yAt(q.Y)-top, 0), raster.MustHex("#def4e8"))
	}
	if c.Position != nil {
		area, err := raster.ParsePath(fmt.Sprintf("%sV%gH%gZ", c.Lines[0].Path, c.Bottom, c.Left))
		if err == nil {
			s.Fill(area.Transform(m), raster.MustHex("#e7eef9"))
		}
	}
	for _, g := range c.Grid {
		s.grid(yAt(g.Y), g.Zero)
		if g.Text != "" {
			s.Text(s.small, s.left-14-s.small.Width(g.Text), yAt(g.Y)+6, inkDim, g.Text)
		}
	}
	s.axisLabels(xAt, s.bottom)
	if q := c.Quadrant; q != nil {
		label := s.locale.Text(q.Label)
		s.Text(s.small, max(s.left, xAt(c.Right)-s.small.Width(label)-10), top+24, raster.MustHex("#245641"), label)
	}
	for i, line := range c.Lines {
		if path, err := raster.ParsePath(line.Path); err == nil {
			s.Stroke(path.Transform(m), 5, s.lineColor(i), true)
		}
	}
	if p := c.Position; p != nil {
		x, y := xAt(p.X), yAt(p.Y)
		s.Fill(raster.Rect(x-1.5, y, 3, bottom-y, 0), inkBrand)
		s.Fill(raster.Ellipse(x, y, 13, 13), inkPaper)
		s.Fill(raster.Ellipse(x, y, 10, 10), inkBrand)
		// The curve only goes up, so there is always room on the left, over it.
		label := s.strong.Cut(displayName(s.strong, c.Subject.Person), 420)
		s.Text(s.strong, max(s.left+8, x-14-s.strong.Width(label)), max(top+22, y-20), inkBrand, label)
		return
	}
	s.lineEnds(labels, xAt, yAt, bottom)
	for _, d := range c.Dots {
		r := d.R * 1.7
		s.Fill(raster.Ellipse(xAt(d.X), yAt(d.Y), r+1.5, r+1.5), inkPaper)
		s.Fill(raster.Ellipse(xAt(d.X), yAt(d.Y), r, r), s.color(d.Class))
	}
	for _, d := range c.Dots {
		if d.Tag == "" {
			continue
		}
		x, y := xAt(d.X), yAt(d.Y)
		s.Fill(raster.Rect(x-1, y+d.R*1.7+2, 2, 26, 0), inkDim)
		from := x - 8
		if d.TagLeft {
			from = x + 8 - s.strong.Width(d.Tag)
		}
		s.Text(s.strong, from, y+d.R*1.7+48, inkText, d.Tag)
	}
}

func (s *shareCard) lineColor(i int) color.RGBA {
	return s.color(cmp.Or(s.chart.Lines[i].Color, fmt.Sprintf("line%d", i)))
}

// lineEnds writes the last value of each line beside it, with enough room between them.
func (s *shareCard) lineEnds(labels []string, xAt, yAt func(float64) float64, bottom float64) {
	const height = 28
	order := make([]int, 0, len(labels))
	for i, line := range s.chart.Lines {
		if line.Path != "" {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(s.chart.Lines[a].Y, s.chart.Lines[b].Y) })
	heights := make([]float64, len(order))
	for n, i := range order {
		heights[n] = yAt(s.chart.Lines[i].Y)
		if n > 0 {
			heights[n] = max(heights[n], heights[n-1]+height)
		}
	}
	limit := bottom
	for n := len(order) - 1; n >= 0; n-- {
		heights[n] = min(heights[n], limit)
		limit = heights[n] - height
	}
	for n, i := range order {
		line := s.chart.Lines[i]
		x, y := xAt(line.X), yAt(line.Y)
		s.Fill(raster.Rect(x-10, y-10, 20, 20, 5), inkPaper)
		s.Fill(raster.Rect(x-8, y-8, 16, 16, 4), s.lineColor(i))
		s.Text(s.strong, x+20, heights[n]+7, inkText, s.strong.Cut(labels[i], shareWidth-8-x-20))
	}
}

func (s *shareCard) intervals() {
	c := s.chart
	s.axisName()
	rows := c.Intervals[:min(len(c.Intervals), shareRows)]
	names, values, hasIcon := 0.0, 0.0, false
	for _, row := range rows {
		names, values = max(names, s.text.Width(displayName(s.text, row.Name))), max(values, s.numbers.Width(row.Value))
		hasIcon = hasIcon || row.Icon != ""
	}
	names = min(names, 380)
	s.left += names + 20
	if hasIcon {
		s.left += 44
	}
	if values > 0 {
		s.right -= values + 24
	}
	bottom := s.bottom
	if len(c.Labels) > 0 {
		bottom -= 30
	}
	height := (bottom - s.top) / float64(len(rows))
	xAt := func(x float64) float64 { return s.left + (x-c.Left)/(c.Right-c.Left)*(s.right-s.left) }
	for _, item := range c.Labels {
		ink := inkGrid
		if item.ZeroPercent() {
			ink = inkText
		}
		s.Fill(raster.Rect(xAt(item.X)-1, s.top, 2, bottom-s.top, 0), ink)
	}
	s.axisLabels(xAt, s.bottom)
	for i, row := range rows {
		y := s.top + height*(float64(i)+.5)
		x := s.left - 20
		if hasIcon {
			s.icon(row.Icon, x-30, y-15, 30)
			x -= 44
		}
		name := s.text.Cut(displayName(s.text, row.Name), names)
		s.Text(s.text, x-s.text.Width(name), y+7, inkText, name)
		ink := s.color(row.Color)
		s.Stroke(raster.Line(raster.Point{X: xAt(row.Low), Y: y}, raster.Point{X: xAt(row.High), Y: y}), 5, ink, true)
		if row.StartColor != "" {
			s.Fill(raster.Ellipse(xAt(row.Start), y, 9, 9), s.color(row.StartColor))
		}
		s.Fill(raster.Ellipse(xAt(row.Mid), y, 13, 13), inkPaper)
		s.Fill(raster.Ellipse(xAt(row.Mid), y, 10.5, 10.5), ink)
		if row.Value != "" {
			x := xAt(row.Mid) + 20
			if row.ValueLeft {
				x = xAt(row.Mid) - 20 - s.numbers.Width(row.Value)
			}
			s.Text(s.numbers, x, y+8, inkText, row.Value)
		}
	}
}

func (s *shareCard) blocks() {
	c := s.chart
	xScale, yScale := (s.right-s.left)/float64(c.Width), (s.bottom-s.top)/float64(c.Height)
	for _, b := range c.Blocks {
		x, y := s.left+b.X*xScale, s.top+b.Y*yScale
		width, height := b.Width*xScale, b.Height*yScale
		s.Fill(raster.Rect(x, y, width, height, 6), pale(s.color(b.Color), .28))
		inside := width - 20
		if b.Icon != "" && min(width, height) > 40 {
			s.icon(b.Icon, x+10, y+10, 28)
			y += 34
			height -= 34
		}
		value := cmp.Or(b.Value, s.blockValue(b))
		if height > 64 && s.text.Width(b.Label) <= inside {
			s.Text(s.text, x+10, y+28, inkText, b.Label)
			y += 27
			height -= 27
		}
		if value != "" && height > 36 && s.numbers.Width(value) <= inside {
			s.Text(s.numbers, x+10, y+28, inkText, value)
		}
	}
}

func (s *shareCard) blockValue(b chart.Block) string {
	for i := range s.chart.Blocks {
		if s.chart.Blocks[i].Label == b.Label && len(s.chart.Bands[i].Tip) > 1 {
			return s.chart.Bands[i].Tip[1].Text
		}
	}
	return ""
}

func (s *shareCard) heat() {
	c := s.chart
	rows, columns := min(len(c.Heat), shareRows), min(len(c.HeatHeaders), 9)
	names := s.text.Width(s.locale.Text(c.Head[0]))
	for _, row := range c.Rows[:rows] {
		names = max(names, s.text.Width(row[0]))
	}
	names = min(names, 280) + 16
	width := (s.right - s.left - names) / float64(columns)
	pictures := slices.ContainsFunc(c.HeatHeaders, func(h chart.HeatHeading) bool { return h.Icon != "" })
	headers, first := c.HeatHeaders[:columns], 0
	if !pictures {
		first = len(c.HeatHeaders) - columns // the latest years
		headers = c.HeatHeaders[first:]
	}
	heads, lines := make([][]string, columns), 0
	for i, h := range headers {
		heads[i] = s.small.Wrap(s.locale.Text(h.Name), width-6, 2)
		lines = max(lines, len(heads[i]))
	}
	head := 12 + 22*float64(lines)
	if pictures {
		head += 38
	}
	for i, h := range headers {
		middle := s.left + names + width*(float64(i)+.5)
		if pictures {
			s.icon(h.Icon, middle-17, s.top, 34)
		}
		for j, line := range heads[i] {
			s.centered(s.small, middle, s.top+head-10-22*float64(len(heads[i])-1-j), inkDim, line)
		}
	}
	tones := shareHeat
	if c.Color == "blue" {
		tones = shareBlueHeat
	}
	height := (s.bottom - s.top - head) / float64(rows)
	for i, row := range c.Heat[:rows] {
		y := s.top + head + height*float64(i)
		s.Text(s.text, s.left, y+height/2+7, inkText, s.text.Cut(c.Rows[i][0], names-12))
		for j, cell := range row[first:min(first+columns, len(row))] {
			x := s.left + names + width*float64(j)
			if cell.Tone >= 0 {
				s.Fill(raster.Rect(x+1.5, y+1.5, width-3, height-3, 4), tones[min(cell.Tone, len(tones)-1)])
			}
			s.centered(s.text, x+width/2, y+height/2+7, inkText, cell.Text)
		}
	}
}
