package web

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/bryanlundberg/wcadata/internal/locale"
)

type staticPage struct {
	body     []byte
	size     int
	language string
	kind     string // content type, HTML when empty
	hasData  bool

	address string // of the English page
	share   shareTags
}

func compressPage(writer *gzip.Writer, body []byte, language string) (staticPage, error) {
	compressed, err := compress(writer, body)
	if err != nil {
		return staticPage{}, err
	}
	return staticPage{body: compressed, size: len(body), language: language}, nil
}

func compress(writer *gzip.Writer, body []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer.Reset(&buf)
	if _, err := writer.Write(body); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return bytes.Clone(buf.Bytes()), nil
}

func decompress(body []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func acceptsGzip(values []string) bool {
	wildcard := false
	for _, value := range values {
		for coding := range strings.SplitSeq(value, ",") {
			name, weight, _ := strings.Cut(coding, ";")
			allowed := true
			if weight != "" {
				key, text, ok := strings.Cut(strings.TrimSpace(weight), "=")
				q, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
				allowed = ok && strings.EqualFold(strings.TrimSpace(key), "q") && err == nil && q > 0 && q <= 1
			}
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "gzip":
				return allowed
			case "*":
				wildcard = allowed
			}
		}
	}
	return wildcard
}

func (p staticPage) serve(w http.ResponseWriter, r *http.Request, etag string) {
	h := w.Header()
	gzipped := false
	if p.language != "" {
		h.Set("Content-Language", p.language)
		h.Add("Vary", "Accept-Encoding")
		etag = localETag((locale.Locale{Tag: p.language}), etag)
		if acceptsGzip(r.Header.Values("Accept-Encoding")) {
			gzipped = true
			etag = strings.TrimSuffix(etag, `"`) + `-gzip"`
		}
	}
	setCache(h)
	h.Set("ETag", etag)
	for _, field := range r.Header.Values("If-None-Match") {
		for candidate := range strings.SplitSeq(field, ",") {
			candidate = strings.TrimPrefix(strings.TrimSpace(candidate), "W/")
			if candidate == etag || candidate == "*" {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
	}
	length := len(p.body)
	if gzipped {
		h.Set("Content-Encoding", "gzip")
	} else if p.language != "" {
		length = p.size
	}
	h.Set("Content-Type", cmp.Or(p.kind, "text/html; charset=utf-8"))
	h.Set("Content-Length", strconv.Itoa(length))
	if r.Method == http.MethodHead {
		return
	}
	if p.language == "" || gzipped {
		w.Write(p.body)
		return
	}
	reader, err := gzip.NewReader(bytes.NewReader(p.body))
	if err != nil {
		h.Del("Content-Length")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer reader.Close()
	io.Copy(w, reader)
}
