package main

import "testing"

func TestSiteAddress(t *testing.T) {
	for address, want := range map[string]bool{
		"https://example.com":             true,
		"http://example.com":              false,
		"https://example.com/":            false,
		"https://example.com; rm -rf x":   false,
		"https://example.com\n-data /etc": false,
		"":                                false,
	} {
		if got := siteAddress.MatchString(address); got != want {
			t.Errorf("%q: %v, want %v", address, got, want)
		}
	}
}
