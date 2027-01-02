package locale

import "strings"

// WithoutLocalName leaves out the name in local letters that the WCA writes in parentheses.
func WithoutLocalName(name string) string {
	name, _, _ = strings.Cut(name, " (")
	return name
}
