package web

import (
	"fmt"
	"html/template"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

type languageLink struct {
	Tag, Name, Path string
}

func href(l locale.Locale, address string) string {
	path, _, _ := strings.Cut(address, "#")
	path, _, _ = strings.Cut(path, "?")
	if l.Translated[path] || l.Translated[levelPath] && (path == levelPath+"/search" || strings.HasPrefix(path, profilePath) || strings.HasPrefix(path, duelPrefix)) {
		return "/" + strings.ToLower(l.Tag) + address
	}
	return address
}

func localScale(l locale.Locale, s scale) scale {
	text, axis := s.text, s.axis
	s.text = func(v float64) string { return l.Decimal(text(v)) }
	s.axis = func(v float64) string { return l.Decimal(axis(v)) }
	return s
}

func percentScale(l locale.Locale) scale {
	s := percentLines
	s.text = func(v float64) string { return l.PercentText(percentLines.text(v)) }
	s.axis = func(v float64) string { return l.PercentText(percentLines.axis(v)) }
	return s
}

func localSeries(l locale.Locale, all []series) []series {
	result := make([]series, len(all))
	for i, metric := range all {
		result[i] = series{l.Text(metric.name), metric.values}
	}
	return result
}

func csvPath(l locale.Locale, address string) string {
	if l.Tag == "en" || l.Tag == "" {
		return address
	}
	return chartDataPrefix + strings.ToLower(l.Tag) + "/" + strings.TrimPrefix(address, chartDataPrefix)
}

func localETag(l locale.Locale, value string) string {
	if l.Tag == "en" || l.Tag == "" {
		return value
	}
	return strings.TrimSuffix(value, `"`) + "-" + l.Tag + `"`
}

func localizedChart(build func(locale.Locale) *chart) *chart {
	c := build(locale.Locale{Tag: "en"})
	c.localized = build
	return c
}

func eventInSentence(l locale.Locale, e snapshot.Event) string {
	if l.Tag == "en" {
		return e.Name
	}
	return l.Text(shortEvent(e))
}

func localizeSection(l locale.Locale, s *section, paths map[string]string, files map[string][]byte) (*section, error) {
	localized := *s
	if s.introduction != nil {
		localized.Heading, localized.Intro = s.introduction(l)
	}
	cards, err := localizeCharts(l, s.Cards, paths, files)
	if err != nil {
		return nil, err
	}
	localized.Cards = cards
	localized.Charts, err = localizeCharts(l, s.Charts, paths, files)
	return &localized, err
}

func localizeCharts(l locale.Locale, charts []*chart, paths map[string]string, files map[string][]byte) ([]*chart, error) {
	result := make([]*chart, 0, len(charts))
	for _, c := range charts {
		if c.localized == nil {
			return nil, fmt.Errorf("chart %s does not have localized data", c.CSVPath)
		}
		local := localizeChart(l, c)
		local.linkBars(paths)
		local.CSVPath = csvPath(l, c.CSVPath)
		body, err := chartCSV(local)
		if err != nil {
			return nil, fmt.Errorf("export %s: %w", local.CSVPath, err)
		}
		files[local.CSVPath] = body
		result = append(result, local)
	}
	return result, nil
}

func localizeChart(l locale.Locale, c *chart) *chart {
	local := c.localized(l)
	local.ID, local.Name, local.Title, local.Color, local.Subject = c.ID, c.Name, c.Title, c.Color, c.Subject
	local.IndexLabel, local.More = c.IndexLabel, c.More
	local.Subheading, local.Range = c.Subheading, c.Range
	return local
}

func parseTemplates(l locale.Locale) (*template.Template, error) {
	return template.New("").Funcs(template.FuncMap{
		"tr": l.Text, "region": l.Region,
		"href":        func(address string) string { return href(l, address) },
		"searchIndex": func() string { return searchPath(l) },
		"rangeEvent": func(event string) string {
			if l.Tag == "en" {
				return event
			}
			return strings.ToLower(l.Tag) + "/" + event
		},
	}).ParseFS(templates, "templates/*.html")
}

func languageLinks(locales []locale.Locale, address string) []languageLink {
	if address == "" {
		return nil
	}
	links := []languageLink{{Tag: "en", Name: "English", Path: address}}
	for _, l := range locales[1:] {
		if href(l, address) != address {
			links = append(links, languageLink{l.Tag, l.Name, href(l, address)})
		}
	}
	if len(links) == 1 {
		return nil
	}
	return links
}
