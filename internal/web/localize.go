package web

import (
	"fmt"
	"html/template"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/chart"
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

func localizeCharts(l locale.Locale, charts []*chart.Chart, paths map[string]string, files map[string][]byte) ([]*chart.Chart, error) {
	result := make([]*chart.Chart, 0, len(charts))
	for _, c := range charts {
		if c.Localized == nil {
			return nil, fmt.Errorf("chart %s does not have localized data", c.CSVPath)
		}
		local := chart.Localize(l, c)
		linkBars(local, paths)
		local.CSVPath = csvPath(l, c.CSVPath)
		body, err := chart.CSV(local)
		if err != nil {
			return nil, fmt.Errorf("export %s: %w", local.CSVPath, err)
		}
		files[local.CSVPath] = body
		result = append(result, local)
	}
	return result, nil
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
