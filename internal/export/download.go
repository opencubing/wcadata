package export

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	// stallTimeout ends a request that has stopped sending data.
	stallTimeout = 30 * time.Second
	// maxFailures is how many requests in a row may fail without progress.
	maxFailures = 5
)

// Download saves the given tables of the ZIP at url as <dir>/<table>.tsv.gz.
// It requests only their part of the ZIP and skips the tables already in dir,
// so dir must belong to a single export. ReadTable verifies the content.
func Download(ctx context.Context, client *http.Client, url, dir string, tables []string) error {
	var missing []string
	for _, table := range tables {
		if _, err := os.Stat(tablePath(dir, table)); errors.Is(err, os.ErrNotExist) {
			missing = append(missing, table)
		} else if err != nil {
			return err
		}
	}
	// The WCA limits how often it can be asked, so do not ask for nothing.
	if len(missing) == 0 {
		return nil
	}
	a, err := openArchive(ctx, client, url)
	if err != nil {
		return err
	}
	return a.download(dir, missing)
}

// archive reads parts of a remote ZIP.
type archive struct {
	ctx        context.Context
	client     *http.Client
	url        string
	size       int64
	retryDelay time.Duration // doubles with each failure in a row
}

func openArchive(ctx context.Context, client *http.Client, url string) (*archive, error) {
	ctxHead, cancel := context.WithTimeout(ctx, stallTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctxHead, http.MethodHead, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("find export: %w", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK || res.ContentLength <= 0 {
		return nil, fmt.Errorf("find export: %s, %d bytes", res.Status, res.ContentLength)
	}
	// The public address redirects to the newest export. Keep the final one, so
	// that every part comes from the same file.
	final := res.Request.URL.String()
	if err := requireHTTPS(final); err != nil {
		return nil, err
	}
	return &archive{ctx: ctx, client: client, url: final, size: res.ContentLength, retryDelay: time.Second}, nil
}

func (a *archive) download(dir string, tables []string) error {
	index, err := zip.NewReader(a, a.size)
	if err != nil {
		return fmt.Errorf("read export index: %w", err)
	}
	files := make(map[string]*zip.File, len(index.File))
	for _, f := range index.File {
		files[f.Name] = f
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, table := range tables {
		f := files["WCA_export_"+table+".tsv"]
		if f == nil {
			return fmt.Errorf("export has no table %q", table)
		}
		if err := a.save(f, tablePath(dir, table)); err != nil {
			return fmt.Errorf("download table %s: %w", table, err)
		}
	}
	return nil
}

func tablePath(dir, table string) string {
	return filepath.Join(dir, table+".tsv.gz")
}

// save stores a ZIP entry as a gzip file. Both formats hold the same deflate
// stream, so wrapping it avoids compressing again.
func (a *archive) save(f *zip.File, path string) (err error) {
	if f.Method != zip.Deflate {
		return fmt.Errorf("unexpected compression method %d", f.Method)
	}
	offset, err := f.DataOffset()
	if err != nil {
		return err
	}

	out, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.part")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			out.Close()
			os.Remove(out.Name())
		}
	}()

	w := bufio.NewWriterSize(out, 1<<20)
	// RFC 1952: magic number, deflate, no flags, no time, unknown system.
	w.Write([]byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255})
	if err := a.copyRange(w, offset, int64(f.CompressedSize64)); err != nil {
		return err
	}
	trailer := binary.LittleEndian.AppendUint32(nil, f.CRC32)
	trailer = binary.LittleEndian.AppendUint32(trailer, uint32(f.UncompressedSize64)) // modulo 2^32, as gzip defines it
	w.Write(trailer)
	if err := w.Flush(); err != nil {
		return err
	}
	if err := out.Sync(); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(out.Name(), path)
}

// ReadAt implements io.ReaderAt, which archive/zip uses to read the index.
func (a *archive) ReadAt(p []byte, offset int64) (int, error) {
	if offset >= a.size {
		return 0, io.EOF
	}
	n := min(int64(len(p)), a.size-offset)
	w := &sliceWriter{p: p[:0:n]}
	if err := a.copyRange(w, offset, n); err != nil {
		return len(w.p), err
	}
	if n < int64(len(p)) {
		return int(n), io.EOF
	}
	return int(n), nil
}

// sliceWriter fills a slice up to its capacity.
type sliceWriter struct{ p []byte }

func (w *sliceWriter) Write(b []byte) (int, error) {
	if len(b) > cap(w.p)-len(w.p) {
		return 0, io.ErrShortBuffer
	}
	w.p = append(w.p, b...)
	return len(b), nil
}

// permanentError marks a failure that a retry cannot fix.
type permanentError struct{ error }

// copyRange writes size bytes from offset to w, and continues where it was
// after a network failure.
func (a *archive) copyRange(w io.Writer, offset, size int64) error {
	if offset < 0 || size < 0 || offset > a.size-size {
		return fmt.Errorf("range %d+%d is outside the export", offset, size)
	}
	failures := 0
	for size > 0 {
		n, err := a.copyOnce(w, offset, size)
		offset += n
		size -= n
		if err == nil {
			continue
		}
		var permanent permanentError
		if errors.As(err, &permanent) || a.ctx.Err() != nil {
			return err
		}
		if n > 0 {
			failures = 0
		}
		failures++
		if failures == maxFailures {
			return fmt.Errorf("gave up after %d failures: %w", failures, err)
		}
		select {
		case <-time.After(a.retryDelay << (failures - 1)):
		case <-a.ctx.Done():
			return a.ctx.Err()
		}
	}
	return nil
}

// copyOnce makes one request and returns how many bytes reached w.
func (a *archive) copyOnce(w io.Writer, offset, size int64) (int64, error) {
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	stalled := time.AfterFunc(stallTimeout, cancel)
	defer stalled.Stop()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.url, nil)
	if err != nil {
		return 0, permanentError{err}
	}
	last := offset + size - 1
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", offset, last))
	res, err := a.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusPartialContent {
		err := fmt.Errorf("get range: %s", res.Status)
		if res.StatusCode >= 500 || res.StatusCode == http.StatusTooManyRequests {
			return 0, err
		}
		return 0, permanentError{err}
	}
	// A different total means that the file was replaced.
	want := fmt.Sprintf("bytes %d-%d/%d", offset, last, a.size)
	if got := res.Header.Get("Content-Range"); got != want {
		return 0, permanentError{fmt.Errorf("get range: got %q, want %q", got, want)}
	}

	var copied int64
	buf := make([]byte, 64<<10)
	for copied < size {
		n, readErr := res.Body.Read(buf[:min(int64(len(buf)), size-copied)])
		stalled.Reset(stallTimeout)
		if n > 0 {
			if _, err := w.Write(buf[:n]); err != nil {
				return copied, permanentError{err}
			}
			copied += int64(n)
		}
		if readErr != nil && copied < size {
			return copied, fmt.Errorf("read range: %w", readErr)
		}
	}
	return copied, nil
}
