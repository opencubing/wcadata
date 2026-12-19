package export

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// makeZip returns an export with a small table and one of about 500 KB that
// barely compresses.
func makeZip(t *testing.T) (file []byte, big string) {
	t.Helper()
	random := rand.New(rand.NewPCG(1, 2))
	var sb strings.Builder
	sb.WriteString("id\tvalue\n")
	for i := range 30_000 {
		fmt.Fprintf(&sb, "%d\t%x\n", i, random.Uint64())
	}
	big = sb.String()

	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range [][2]string{
		{"README.md", "made-up export"},
		{"WCA_export_events.tsv", "id\tname\n333\tCube\n"},
		{"WCA_export_big.tsv", big},
	} {
		w, err := z.Create(f[0])
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(f[1]))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), big
}

func readAll(t *testing.T, dir, table string, columns ...string) (string, error) {
	t.Helper()
	var sb strings.Builder
	sb.WriteString(strings.Join(columns, "\t") + "\n")
	err := ReadTable(dir, table, columns, func(values [][]byte) error {
		sb.Write(bytes.Join(values, []byte("\t")))
		sb.WriteByte('\n')
		return nil
	})
	return sb.String(), err
}

func TestDownload(t *testing.T) {
	file, big := makeZip(t)
	requests := 0
	mux := http.NewServeMux()
	mux.Handle("/latest", http.RedirectHandler("/export.zip", http.StatusFound))
	mux.HandleFunc("/export.zip", func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(file))
	})
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()

	dir := t.TempDir()
	if err := Download(t.Context(), srv.Client(), srv.URL+"/latest", dir, []string{"events", "big"}); err != nil {
		t.Fatal(err)
	}
	if got, err := readAll(t, dir, "big", "id", "value"); err != nil || got != big {
		t.Errorf("big table differs after the download: %d bytes, want %d, error %v", len(got), len(big), err)
	}
	if got, err := readAll(t, dir, "events", "name", "id"); err != nil || got != "name\tid\nCube\t333\n" {
		t.Errorf("events = %q, error %v", got, err)
	}

	requests = 0
	if err := Download(t.Context(), srv.Client(), srv.URL+"/latest", dir, []string{"events", "big"}); err != nil {
		t.Fatal(err)
	}
	if requests != 0 {
		t.Errorf("a download of saved tables made %d requests", requests)
	}

	err := Download(t.Context(), srv.Client(), srv.URL+"/latest", dir, []string{"missing"})
	if err == nil || !strings.Contains(err.Error(), `no table "missing"`) {
		t.Errorf("missing table: got error %v", err)
	}
}

func TestDownloadFailures(t *testing.T) {
	file, big := makeZip(t)
	tests := []struct {
		name string
		// get answers a range request; serve is the working answer.
		get     func(w http.ResponseWriter, r *http.Request, request int, serve http.HandlerFunc)
		wantErr string
	}{
		{"connection drops after some data", func(w http.ResponseWriter, r *http.Request, _ int, serve http.HandlerFunc) {
			serve(&droppingWriter{ResponseWriter: w, left: 100_000}, r)
		}, ""},
		{"temporary errors", func(w http.ResponseWriter, r *http.Request, request int, serve http.HandlerFunc) {
			if request%3 != 0 {
				http.Error(w, "busy", http.StatusServiceUnavailable)
				return
			}
			serve(w, r)
		}, ""},
		{"server always fails", func(w http.ResponseWriter, r *http.Request, _ int, _ http.HandlerFunc) {
			http.Error(w, "busy", http.StatusServiceUnavailable)
		}, "gave up after 5 failures"},
		{"export deleted", func(w http.ResponseWriter, r *http.Request, _ int, _ http.HandlerFunc) {
			http.NotFound(w, r)
		}, "404"},
		{"ranges ignored", func(w http.ResponseWriter, r *http.Request, _ int, _ http.HandlerFunc) {
			w.Write(file)
		}, "200 OK"},
		{"export replaced", func(w http.ResponseWriter, r *http.Request, _ int, _ http.HandlerFunc) {
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(append(bytes.Clone(file), 0)))
		}, "want"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := 0
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				serve := func(w http.ResponseWriter, r *http.Request) {
					http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(file))
				}
				if r.Method == http.MethodHead {
					serve(w, r)
					return
				}
				request++
				tt.get(w, r, request, serve)
			}))
			defer srv.Close()

			a, err := openArchive(t.Context(), srv.Client(), srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			a.retryDelay = 0
			dir := t.TempDir()
			err = a.download(dir, []string{"big"})
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("got error %v, want %q", err, tt.wantErr)
				}
				if left, _ := os.ReadDir(dir); len(left) != 0 {
					t.Errorf("failed download left %v", left)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, err := readAll(t, dir, "big", "id", "value"); err != nil || got != big {
				t.Errorf("table differs after the download: error %v", err)
			}
		})
	}
}

// droppingWriter cuts the connection once it has sent some bytes.
type droppingWriter struct {
	http.ResponseWriter
	left int
}

func (w *droppingWriter) Write(p []byte) (int, error) {
	if len(p) > w.left {
		w.ResponseWriter.Write(p[:w.left])
		w.ResponseWriter.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	}
	w.left -= len(p)
	return w.ResponseWriter.Write(p)
}

func TestDownloadRejectsPlainHTTP(t *testing.T) {
	file, _ := makeZip(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(file))
	}))
	defer srv.Close()
	err := Download(t.Context(), srv.Client(), srv.URL, t.TempDir(), []string{"events"})
	if err == nil || !strings.Contains(err.Error(), "not https") {
		t.Errorf("got error %v", err)
	}
}

func TestReadTableDetectsCorruption(t *testing.T) {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	w.Write([]byte("id\n1\n"))
	w.Close()
	data := buf.Bytes()
	data[len(data)-8] ^= 1 // first byte of the checksum

	dir := t.TempDir()
	if err := os.WriteFile(tablePath(dir, "t"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readAll(t, dir, "t", "id"); !errors.Is(err, gzip.ErrChecksum) {
		t.Errorf("got error %v, want %v", err, gzip.ErrChecksum)
	}
}
