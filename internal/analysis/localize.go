package analysis

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

const (
	ChartDataPrefix  = "/chart-data/"
	ChartRangePrefix = "/chart-range/"
)

func CSVPath(l locale.Locale, address string) string {
	if l.Tag == "en" || l.Tag == "" {
		return address
	}
	return ChartDataPrefix + strings.ToLower(l.Tag) + "/" + strings.TrimPrefix(address, ChartDataPrefix)
}

func LocalizeSection(l locale.Locale, s *Section, paths map[string]string, files map[string][]byte) (*Section, error) {
	localized := *s
	if s.Introduction != nil {
		localized.Heading, localized.Intro = s.Introduction(l)
	}
	cards, err := LocalizeCharts(l, s.Cards, paths, files)
	if err != nil {
		return nil, err
	}
	localized.Cards = cards
	localized.Charts, err = LocalizeCharts(l, s.Charts, paths, files)
	return &localized, err
}

func LocalizeCharts(l locale.Locale, charts []*chart.Chart, paths map[string]string, files map[string][]byte) ([]*chart.Chart, error) {
	result := make([]*chart.Chart, 0, len(charts))
	for _, c := range charts {
		if c.Localized == nil {
			return nil, fmt.Errorf("chart %s does not have localized data", c.CSVPath)
		}
		local := chart.Localize(l, c)
		LinkBars(local, paths)
		local.CSVPath = CSVPath(l, c.CSVPath)
		body, err := chart.CSV(local)
		if err != nil {
			return nil, fmt.Errorf("export %s: %w", local.CSVPath, err)
		}
		files[local.CSVPath] = body
		result = append(result, local)
	}
	return result, nil
}

const AboutPath = "/about"

func LinkBars(c *chart.Chart, paths map[string]string) {
	for i := range c.Bands {
		if b := &c.Bands[i]; b.Path == "" {
			if key := cmp.Or(b.Icon, b.LinkIcon); key != "" {
				b.Path = paths[key]
				// An event or a country without a page has no link to take the focus.
				b.Focus = b.Path == ""
			}
		}
	}
}
