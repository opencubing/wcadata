package web

import (
	"compress/gzip"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

// builder renders and compresses, before serving anything, all that is the same for everyone.
type builder struct {
	*renderer
	compressor *gzip.Writer
	iconPaths  map[string]string
	pages      map[string]staticPage
	csv        map[string][]byte
	csvOf      map[*chart.Chart][]byte // the front page shows charts of other pages
}

func newBuilder(rd *renderer, iconPaths map[string]string) (*builder, error) {
	compressor, err := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
	if err != nil {
		return nil, fmt.Errorf("initialize page compressor: %w", err)
	}
	return &builder{renderer: rd, compressor: compressor, iconPaths: iconPaths,
		pages: make(map[string]staticPage), csv: make(map[string][]byte), csvOf: make(map[*chart.Chart][]byte)}, nil
}

func (b *builder) addDistributions(events []*analysis.EventPage) error {
	for _, p := range events {
		if p.Distributions == nil {
			continue
		}
		for _, l := range b.locales {
			if l.Tag == "en" || l.Translated[p.Path] {
				if err := p.Distributions.AddCSV(b.csv, l); err != nil {
					return fmt.Errorf("export %s time distributions for %s: %w", l.Tag, p.Event.ID, err)
				}
			}
		}
	}
	return nil
}

// addPage adds the page in each language that has it, and the data of its charts.
func (b *builder) addPage(p page) error {
	if err := b.addCharts(p); err != nil {
		return err
	}
	if err := b.addRendered(p, b.locales[0]); err != nil {
		return err
	}
	for _, l := range b.locales[1:] {
		if !l.Translated[p.Canonical] {
			continue
		}
		local, err := b.localize(p, l)
		if err != nil {
			return fmt.Errorf("localize %s: %w", href(l, p.Canonical), err)
		}
		if err := b.addRendered(local, l); err != nil {
			return err
		}
	}
	return nil
}

func (b *builder) addCharts(p page) error {
	for _, c := range p.charts() {
		analysis.LinkBars(c, b.iconPaths)
		c.CSVPath = path.Join(analysis.ChartDataPrefix, p.Canonical, c.ID+".csv")
		body, ok := b.csvOf[c]
		if !ok {
			var err error
			if body, err = chart.CSV(c); err != nil {
				return fmt.Errorf("export chart %s: %w", c.CSVPath, err)
			}
			b.csvOf[c] = body
		}
		b.csv[c.CSVPath] = body
	}
	return nil
}

func (b *builder) addRendered(p page, l locale.Locale) error {
	target := href(l, p.Canonical)
	body, err := b.render(p, l)
	if err != nil {
		return fmt.Errorf("render %s: %w", target, err)
	}
	rendered, err := compressPage(b.compressor, body, l.Tag)
	if err != nil {
		return fmt.Errorf("compress %s: %w", target, err)
	}
	rendered.hasData, rendered.address, rendered.share = !p.About && p.Legal == "", p.Canonical, b.fill(p, l).Share
	b.pages[target] = rendered
	return nil
}

func (b *builder) localize(p page, l locale.Locale) (page, error) {
	var err error
	switch {
	case p.Home != nil:
		if p.Home, err = analysis.LocalizeHome(l, p.Home, b.iconPaths, b.csv); err != nil {
			return page{}, err
		}
	case p.Countries != nil:
		charts, err := analysis.LocalizeCharts(l, p.charts(), b.iconPaths, b.csv)
		if err != nil {
			return page{}, err
		}
		view := *p.Countries
		view.Chart = charts[0]
		if len(charts) > 1 {
			view.Scatter = charts[1]
		}
		p.Countries = &view
	case p.Charts != nil:
		translatesIntro := p.Charts.Introduction != nil
		if p.Charts, err = analysis.LocalizeSection(l, p.Charts, b.iconPaths, b.csv); err != nil {
			return page{}, err
		}
		if translatesIntro {
			p.Title, p.Description = p.Charts.Heading, p.Charts.Intro
		}
	}
	if p.metadata != nil {
		p.Title, p.Description = p.metadata(l)
	}
	return p, nil
}

// missingPages gives the "not found" page by the first part of an address, empty for English.
func (b *builder) missingPages() (map[string]missingPage, error) {
	missing := make(map[string]missingPage)
	for _, l := range b.locales {
		if l.Tag != "en" && len(l.Translated) == 0 {
			continue
		}
		body, err := b.render(page{Title: "Page not found"}, l)
		if err != nil {
			return nil, err
		}
		if l.Tag == "en" {
			missing[""] = missingPage{body: body}
		} else {
			missing[strings.ToLower(l.Tag)] = missingPage{body, l.Tag}
		}
	}
	return missing, nil
}

func (b *builder) compressedCSV() (map[string][]byte, error) {
	// The comparison of 3x3x3 is also served without the event in its address.
	if body, ok := b.csv[analysis.ChartDataPrefix+"level/333/compare.csv"]; ok {
		b.csv[analysis.ChartDataPrefix+"level/compare.csv"] = body
	}
	files := make(map[string][]byte, len(b.csv))
	// Several paths can share one chart's file: compress each file once.
	done := make(map[*byte][]byte)
	for address, body := range b.csv {
		compressed, ok := done[&body[0]]
		if !ok {
			var err error
			if compressed, err = compress(b.compressor, body); err != nil {
				return nil, fmt.Errorf("compress %s: %w", address, err)
			}
			done[&body[0]] = compressed
		}
		files[address] = compressed
	}
	return files, nil
}
