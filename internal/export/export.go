// Package export downloads the public WCA results export and reads its tables.
package export

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// LatestURL is the WCA endpoint that describes the newest export.
const LatestURL = "https://www.worldcubeassociation.org/api/v0/export/public"

// majorVersion is the export format this package understands.
const majorVersion = "2"

// Info describes a published export.
type Info struct {
	Date    time.Time
	Version string
	// TSVURL is the address of the ZIP with one TSV file per table.
	TSVURL string
}

// Latest asks for the newest export. It fails if the major format version is
// not the one this package understands.
func Latest(ctx context.Context, client *http.Client, url string) (Info, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Info{}, err
	}
	res, err := client.Do(req)
	if err != nil {
		return Info{}, fmt.Errorf("get latest export: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Info{}, fmt.Errorf("get latest export: %s", res.Status)
	}

	var body struct {
		Date    time.Time `json:"export_date"`
		Version string    `json:"export_version"`
		TSVURL  string    `json:"tsv_url"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return Info{}, fmt.Errorf("decode latest export: %w", err)
	}
	// The API says "v2.0.2" and the export's README "2.0.2".
	if major, _, _ := strings.Cut(strings.TrimPrefix(body.Version, "v"), "."); major != majorVersion {
		return Info{}, fmt.Errorf("export format %q is not supported, want major version %s", body.Version, majorVersion)
	}
	if body.Date.IsZero() {
		return Info{}, fmt.Errorf("latest export has no date")
	}
	if err := requireHTTPS(body.TSVURL); err != nil {
		return Info{}, err
	}
	return Info{Date: body.Date, Version: body.Version, TSVURL: body.TSVURL}, nil
}

func requireHTTPS(address string) error {
	u, err := url.Parse(address)
	if err != nil {
		return fmt.Errorf("export address: %w", err)
	}
	if u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("export address %q is not https", address)
	}
	return nil
}
