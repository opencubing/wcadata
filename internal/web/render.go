package web

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/bryanlundberg/wcadata/internal/analysis"
	"github.com/bryanlundberg/wcadata/internal/chart"
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

// renderer writes a page in any language, with what all pages have in common.
type renderer struct {
	site, version string
	updated       time.Time
	operator      Operator
	locales       []locale.Locale // English first
	templates     map[string]*template.Template

	menu   []menuItem
	level  *analysis.Link
	footer []analysis.Group
}

func newRenderer(data *snapshot.Snapshot, c *content, version, site string, operator Operator) (*renderer, error) {
	locales, err := locale.Load()
	if err != nil {
		return nil, err
	}
	rd := &renderer{
		site: site, version: version, updated: data.ExportDate.UTC(), operator: operator,
		locales: locales, templates: make(map[string]*template.Template, len(locales)),
		menu: c.menu, level: c.level, footer: c.footer,
	}
	for _, l := range locales {
		if l.Tag != "en" {
			for _, country := range data.Countries {
				if name := l.Region(country.ISO2, country.Name); name != country.Name {
					l.Messages[country.Name] = name
				}
			}
		}
		if rd.templates[l.Tag], err = parseTemplates(l); err != nil {
			return nil, fmt.Errorf("parse %s templates: %w", l.Tag, err)
		}
	}
	return rd, nil
}

func (rd *renderer) render(p page, l locale.Locale) ([]byte, error) {
	var buf bytes.Buffer
	err := rd.templates[l.Tag].ExecuteTemplate(&buf, "page.html", rd.fill(p, l))
	return buf.Bytes(), err
}

func (rd *renderer) fill(p page, l locale.Locale) page {
	p.Version, p.Site, p.Menu, p.Level, p.Footer = rd.version, rd.site, rd.menu, rd.level, rd.footer
	p.Language, p.Languages = l.Tag, languageLinks(rd.locales, p.Canonical)
	p.Parent = parentOf(p)
	p.Canonical = href(l, p.Canonical)
	p.Title, p.Description = l.Text(p.Title), l.Text(p.Description)
	p.ExportDate = rd.date(l)
	p.Operator = rd.operator
	p.Share = rd.tags(p, l)
	return p
}

// tags needs the title and the address in the language of the page.
func (rd *renderer) tags(p page, l locale.Locale) shareTags {
	tags := shareTags{Title: p.Title, Description: p.Description, URL: rd.site + p.Canonical,
		Image: rd.site + "/share-2.png", Alt: l.Text("A chart made of cube stickers: how many people have each 3x3x3 average.")}
	if p.Shared != nil {
		return rd.picture(tags, l, p.Shared.CSVPath, p.Shared).about(l, p.Shared)
	}
	if c := p.leadChart(); c != nil {
		return rd.picture(tags, l, c.CSVPath, c)
	}
	return tags
}

func (rd *renderer) picture(tags shareTags, l locale.Locale, csvPath string, c *chart.Chart) shareTags {
	return tags.pictured(l, rd.site, csvPath, rd.exportDate(), c)
}

func (rd *renderer) date(l locale.Locale) string { return l.Date(rd.updated) }

func (rd *renderer) exportDate() string { return rd.updated.Format(time.DateOnly) }

// etag works for every page, which depends only on its address, the release and the data.
func (rd *renderer) etag() string { return fmt.Sprintf(`"%s-%d"`, rd.version, rd.updated.Unix()) }
