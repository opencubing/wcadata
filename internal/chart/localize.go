package chart

import "github.com/bryanlundberg/wcadata/internal/locale"

func Localized(build func(locale.Locale) *Chart) *Chart {
	c := build(locale.Locale{Tag: "en"})
	c.Localized = build
	return c
}

func Localize(l locale.Locale, c *Chart) *Chart {
	local := c.Localized(l)
	local.ID, local.Name, local.Title, local.Color, local.Subject = c.ID, c.Name, c.Title, c.Color, c.Subject
	local.IndexLabel, local.More = c.IndexLabel, c.More
	local.Subheading, local.Range = c.Subheading, c.Range
	return local
}
