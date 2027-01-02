// Package locale translates the texts of the site and writes numbers and dates as each language does.
package locale

import (
	"embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

//go:embed catalogs/*.json
var catalogs embed.FS

type Locale struct {
	Tag, Name string
	Messages  map[string]string
	Regions   map[string]string
	Pages     []string // as the catalog lists them: "/countries/*" stands for many
	Number    struct {
		Group, Decimal, PercentSpace string
		// PercentFirst puts the sign before the number, as in Turkish "%12".
		PercentFirst bool
	}
	Translated map[string]bool `json:"-"` // the pages that exist in this language
}

func Load() ([]Locale, error) {
	locales := []Locale{{Tag: "en", Name: "English"}}
	files, err := catalogs.ReadDir("catalogs")
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		body, err := catalogs.ReadFile("catalogs/" + file.Name())
		if err != nil {
			return nil, err
		}
		var l Locale
		if err := json.Unmarshal(body, &l); err != nil {
			return nil, fmt.Errorf("read %s: %w", file.Name(), err)
		}
		if file.Name() != l.Tag+".json" || l.Tag == "en" || l.Tag == "" || l.Name == "" {
			return nil, fmt.Errorf("invalid locale in %s", file.Name())
		}
		if l.Messages == nil {
			return nil, fmt.Errorf("%s has no message catalog", file.Name())
		}
		l.Translated = make(map[string]bool, len(l.Pages))
		for _, p := range l.Pages {
			if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, "?#") || l.Translated[p] ||
				strings.Contains(p, "*") && p != "/countries/*" {
				return nil, fmt.Errorf("%s: invalid or duplicate localized path %q", l.Tag, p)
			}
			l.Translated[p] = true
		}
		locales = append(locales, l)
	}
	return locales, nil
}

func (l Locale) Text(source string, values ...any) string {
	if translated := l.Messages[source]; translated != "" {
		source = translated
	}
	if len(values) != 0 {
		return fmt.Sprintf(source, values...)
	}
	return source
}

func (l Locale) Date(t time.Time) string {
	if l.Tag == "en" {
		return t.Format("January 2, 2006")
	}
	month := l.Text(t.Month().String())
	if inDate := l.Messages["Date "+t.Month().String()]; inDate != "" {
		month = inDate
	}
	return l.Text("%[2]s %[1]d, %[3]d", t.Day(), month, t.Year())
}

func (l Locale) ShortMonth(name string) string {
	if short := l.Messages["Short "+name]; short != "" {
		return short
	}
	return name[:3]
}

func (l Locale) Count(n int) string {
	return l.GroupedCount(FormatCount(n))
}

func (l Locale) GroupedCount(s string) string {
	if l.Number.Group != "" {
		s = strings.ReplaceAll(s, ",", l.Number.Group)
	}
	return s
}

func (l Locale) CompactCount(n int) string {
	if n < 10_000 {
		return l.Count(n)
	}
	value := strings.TrimSuffix(Compact(n), "K")
	return l.Text("%sK", l.Decimal(value))
}

func (l Locale) CompactLabel(text string, n int) string {
	switch {
	case strings.HasSuffix(text, "K"):
		return l.Text("%sK", l.Decimal(strings.TrimSuffix(text, "K")))
	case strings.HasSuffix(text, "M"):
		return l.Text("%sM", l.Decimal(strings.TrimSuffix(text, "M")))
	default:
		return l.Count(n)
	}
}

func (l Locale) Percentage(share float64, n int) string {
	return l.PercentText(Percent(share, n))
}

func (l Locale) Decimal(s string) string {
	if l.Number.Decimal != "" {
		return strings.ReplaceAll(s, ".", l.Number.Decimal)
	}
	return s
}

var percentAfterNumber = regexp.MustCompile(`(\d[\d.,]*)%`)

func (l Locale) PercentText(s string) string {
	if l.Number.PercentFirst {
		s = percentAfterNumber.ReplaceAllString(s, "%$1")
	}
	if l.Number.PercentSpace != "" {
		s = strings.ReplaceAll(s, "%", l.Number.PercentSpace+"%")
	}
	return l.Decimal(s)
}

func (l Locale) Labels(source ...string) []string {
	labels := make([]string, len(source))
	for i, text := range source {
		labels[i] = l.Text(text)
	}
	return labels
}

func (l Locale) Region(code, name string) string {
	if region := l.Regions[strings.ToUpper(code)]; region != "" {
		return region
	}
	return l.Text(name)
}
