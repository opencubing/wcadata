package analysis

import (
	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func EventInSentence(l locale.Locale, e snapshot.Event) string {
	if l.Tag == "en" {
		return e.Name
	}
	return l.Text(ShortEvent(e))
}
