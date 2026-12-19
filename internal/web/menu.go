package web

// group is a list of links with a name. ID is its anchor in the page of its
// section, or empty if it is not there.
type group struct {
	ID, Name string
	Links    []link
}

// buildMenu returns the links of the header and the button of the level page, or
// nil if there is none.
func buildMenu(sections []*section) (menu []link, level *link) {
	menu = []link{{Path: "/", Text: "Overview"}}
	for _, s := range sections {
		if l := (link{Path: s.Path, Text: s.Name}); s.Path == levelPath {
			level = &l
		} else {
			menu = append(menu, l)
		}
	}
	return append(menu, link{Path: aboutPath, Text: "About"}), level
}
