package web

import (
	"html/template"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/locale"
)

type languageLink struct {
	Tag, Name, Path string
}

func href(l locale.Locale, address string) string {
	path, _, _ := strings.Cut(address, "#")
	path, _, _ = strings.Cut(path, "?")
	if l.Translated[path] || l.Translated[analysis.LevelPath] && (path == analysis.LevelPath+"/search" || strings.HasPrefix(path, analysis.ProfilePath) || strings.HasPrefix(path, analysis.DuelPrefix)) {
		return "/" + strings.ToLower(l.Tag) + address
	}
	return address
}

func localETag(l locale.Locale, value string) string {
	if l.Tag == "en" || l.Tag == "" {
		return value
	}
	return strings.TrimSuffix(value, `"`) + "-" + l.Tag + `"`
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
