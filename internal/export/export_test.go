package export

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLatest(t *testing.T) {
	const valid = `{"export_date":"2026-01-02T00:30:16Z","export_version":"v2.0.2","tsv_url":"https://example.com/tsv"}`
	tests := []struct {
		name, body string
		status     int
		wantErr    string
	}{
		{"valid", valid, 200, ""},
		{"minor version and no prefix", strings.Replace(valid, "v2.0.2", "2.7.0", 1), 200, ""},
		{"new major version", strings.Replace(valid, "v2.0.2", "v3.0.0", 1), 200, "not supported"},
		{"major version starting with 2", strings.Replace(valid, "v2.0.2", "v20.0.0", 1), 200, "not supported"},
		{"no version", `{}`, 200, "not supported"},
		{"no date", `{"export_version":"v2.0.2","tsv_url":"https://example.com/tsv"}`, 200, "no date"},
		{"plain http", strings.Replace(valid, "https:", "http:", 1), 200, "not https"},
		{"server error", valid, 503, "503"},
		{"not JSON", `<html>`, 200, "decode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			info, err := Latest(t.Context(), srv.Client(), srv.URL)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("got error %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if want := time.Date(2026, 1, 2, 0, 30, 16, 0, time.UTC); !info.Date.Equal(want) || info.TSVURL != "https://example.com/tsv" {
				t.Errorf("got %+v", info)
			}
		})
	}
}
