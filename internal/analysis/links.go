package analysis

type Link struct {
	Path, Text, Title string
	Icon              string
	Current           bool
}

// ID is its anchor in the page of its section, or empty if it is not there.
type Group struct {
	ID, Name string
	Links    []Link
	More     *Link
}
