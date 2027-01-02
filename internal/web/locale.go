package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

//go:embed locale-*.json
var localeFiles embed.FS

type locale struct {
	Tag, Name string
	Messages  map[string]string
	Regions   map[string]string
	Pages     []string
	Number    struct {
		Group, Decimal, PercentSpace string
		// PercentFirst puts the sign before the number, as in Turkish "%12".
		PercentFirst bool
	}
	pages map[string]bool
}

type languageLink struct {
	Tag, Name, Path string
}

func loadLocales() ([]locale, error) {
	locales := []locale{{Tag: "en", Name: "English"}}
	files, err := localeFiles.ReadDir(".")
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		body, err := localeFiles.ReadFile(file.Name())
		if err != nil {
			return nil, err
		}
		var l locale
		if err := json.Unmarshal(body, &l); err != nil {
			return nil, fmt.Errorf("read %s: %w", file.Name(), err)
		}
		if file.Name() != "locale-"+l.Tag+".json" || l.Tag == "en" || l.Tag == "" || l.Name == "" {
			return nil, fmt.Errorf("invalid locale in %s", file.Name())
		}
		if l.Messages == nil {
			return nil, fmt.Errorf("%s has no message catalog", file.Name())
		}
		l.pages = make(map[string]bool, len(l.Pages))
		for _, p := range l.Pages {
			if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, "?#") || l.pages[p] ||
				strings.Contains(p, "*") && p != "/countries/*" {
				return nil, fmt.Errorf("%s: invalid or duplicate localized path %q", l.Tag, p)
			}
			l.pages[p] = true
		}
		locales = append(locales, l)
	}
	return locales, nil
}

func (l locale) text(source string, values ...any) string {
	if translated := l.Messages[source]; translated != "" {
		source = translated
	}
	if len(values) != 0 {
		return fmt.Sprintf(source, values...)
	}
	return source
}

func (l locale) href(address string) string {
	path, _, _ := strings.Cut(address, "#")
	path, _, _ = strings.Cut(path, "?")
	if l.pages[path] || l.pages[levelPath] && (path == levelPath+"/search" || strings.HasPrefix(path, profilePath) || strings.HasPrefix(path, duelPrefix)) {
		return "/" + strings.ToLower(l.Tag) + address
	}
	return address
}

func (l locale) date(t time.Time) string {
	if l.Tag == "en" {
		return t.Format("January 2, 2006")
	}
	month := l.text(t.Month().String())
	if inDate := l.Messages["Date "+t.Month().String()]; inDate != "" {
		month = inDate
	}
	return l.text("%[2]s %[1]d, %[3]d", t.Day(), month, t.Year())
}

func (l locale) shortMonth(name string) string {
	if short := l.Messages["Short "+name]; short != "" {
		return short
	}
	return name[:3]
}

func (l locale) count(n int) string {
	return l.groupedCount(formatCount(n))
}

func (l locale) groupedCount(s string) string {
	if l.Number.Group != "" {
		s = strings.ReplaceAll(s, ",", l.Number.Group)
	}
	return s
}

func (l locale) compactCount(n int) string {
	if n < 10_000 {
		return l.count(n)
	}
	value := strings.TrimSuffix(compact(n), "K")
	return l.text("%sK", l.decimal(value))
}

func (l locale) compactLabel(text string, n int) string {
	switch {
	case strings.HasSuffix(text, "K"):
		return l.text("%sK", l.decimal(strings.TrimSuffix(text, "K")))
	case strings.HasSuffix(text, "M"):
		return l.text("%sM", l.decimal(strings.TrimSuffix(text, "M")))
	default:
		return l.count(n)
	}
}

func (l locale) scale(s scale) scale {
	text, axis := s.text, s.axis
	s.text = func(v float64) string { return l.decimal(text(v)) }
	s.axis = func(v float64) string { return l.decimal(axis(v)) }
	return s
}

func (l locale) percentScale() scale {
	s := percentLines
	s.text = func(v float64) string { return l.percentText(percentLines.text(v)) }
	s.axis = func(v float64) string { return l.percentText(percentLines.axis(v)) }
	return s
}

func (l locale) series(all []series) []series {
	result := make([]series, len(all))
	for i, metric := range all {
		result[i] = series{l.text(metric.name), metric.values}
	}
	return result
}

func (l locale) percentage(share float64, n int) string {
	return l.percentText(percent(share, n))
}

func (l locale) decimal(s string) string {
	if l.Number.Decimal != "" {
		return strings.ReplaceAll(s, ".", l.Number.Decimal)
	}
	return s
}

var percentAfterNumber = regexp.MustCompile(`(\d[\d.,]*)%`)

func (l locale) percentText(s string) string {
	if l.Number.PercentFirst {
		s = percentAfterNumber.ReplaceAllString(s, "%$1")
	}
	if l.Number.PercentSpace != "" {
		s = strings.ReplaceAll(s, "%", l.Number.PercentSpace+"%")
	}
	return l.decimal(s)
}

func (l locale) csvPath(address string) string {
	if l.Tag == "en" || l.Tag == "" {
		return address
	}
	return chartDataPrefix + strings.ToLower(l.Tag) + "/" + strings.TrimPrefix(address, chartDataPrefix)
}

func (l locale) etag(value string) string {
	if l.Tag == "en" || l.Tag == "" {
		return value
	}
	return strings.TrimSuffix(value, `"`) + "-" + l.Tag + `"`
}

func localizedChart(build func(locale) *chart) *chart {
	c := build(locale{Tag: "en"})
	c.localized = build
	return c
}

func (l locale) labels(source ...string) []string {
	labels := make([]string, len(source))
	for i, text := range source {
		labels[i] = l.text(text)
	}
	return labels
}

func (l locale) region(code, name string) string {
	if region := l.Regions[strings.ToUpper(code)]; region != "" {
		return region
	}
	return l.text(name)
}

func (l locale) eventInSentence(e snapshot.Event) string {
	if l.Tag == "en" {
		return e.Name
	}
	return l.text(shortEvent(e))
}

func (l locale) localizeSection(s *section, paths map[string]string, files map[string][]byte) (*section, error) {
	localized := *s
	if s.introduction != nil {
		localized.Heading, localized.Intro = s.introduction(l)
	}
	cards, err := l.localizeCharts(s.Cards, paths, files)
	if err != nil {
		return nil, err
	}
	localized.Cards = cards
	localized.Charts, err = l.localizeCharts(s.Charts, paths, files)
	return &localized, err
}

func (l locale) localizeCharts(charts []*chart, paths map[string]string, files map[string][]byte) ([]*chart, error) {
	result := make([]*chart, 0, len(charts))
	for _, c := range charts {
		if c.localized == nil {
			return nil, fmt.Errorf("chart %s does not have localized data", c.CSVPath)
		}
		local := l.localizeChart(c)
		local.linkBars(paths)
		local.CSVPath = l.csvPath(c.CSVPath)
		body, err := chartCSV(local)
		if err != nil {
			return nil, fmt.Errorf("export %s: %w", local.CSVPath, err)
		}
		files[local.CSVPath] = body
		result = append(result, local)
	}
	return result, nil
}

func (l locale) localizeChart(c *chart) *chart {
	local := c.localized(l)
	local.ID, local.Name, local.Title, local.Color, local.Subject = c.ID, c.Name, c.Title, c.Color, c.Subject
	local.IndexLabel, local.More = c.IndexLabel, c.More
	local.Subheading, local.Range = c.Subheading, c.Range
	return local
}

func (l locale) templates() (*template.Template, error) {
	return template.New("").Funcs(template.FuncMap{
		"tr": l.text, "href": l.href, "region": l.region, "searchIndex": l.searchPath,
		"rangeEvent": func(event string) string {
			if l.Tag == "en" {
				return event
			}
			return strings.ToLower(l.Tag) + "/" + event
		},
	}).ParseFS(templates, "templates/*.html")
}

func languageLinks(locales []locale, address string) []languageLink {
	if address == "" {
		return nil
	}
	links := []languageLink{{Tag: "en", Name: "English", Path: address}}
	for _, l := range locales[1:] {
		if l.href(address) != address {
			links = append(links, languageLink{l.Tag, l.Name, l.href(address)})
		}
	}
	if len(links) == 1 {
		return nil
	}
	return links
}
