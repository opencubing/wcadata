package web

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
)

// Browsers and other sites keep these files for good: a changed one needs a new name.
//
//go:embed static/fonts/*.woff2 static/icons/*.svg static/icons/*.png static/icons/*.ico static/images/*.png static/js/*.js
var static embed.FS

var staticTypes = map[string]string{
	".ico":   "image/x-icon",
	".js":    "text/javascript; charset=utf-8",
	".png":   "image/png",
	".svg":   "image/svg+xml",
	".woff2": "font/woff2",
}

func addStaticRoutes(mux *http.ServeMux) error {
	return fs.WalkDir(static, "static", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		kind := staticTypes[path.Ext(file)]
		if kind == "" {
			return fmt.Errorf("serve %s: unknown type", file)
		}
		body, err := static.ReadFile(file)
		if err != nil {
			return err
		}
		address := "/" + entry.Name()
		if strings.HasPrefix(file, "static/fonts/") {
			address = "/fonts/" + entry.Name()
		}
		cache := "public, max-age=31536000, immutable"
		if address == "/favicon.ico" {
			// Browsers ask for this exact name, so a changed file cannot get a new one.
			cache = "public, max-age=86400"
		}
		mux.HandleFunc("GET "+address, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", cache)
			w.Header().Set("Content-Type", kind)
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.Write(body)
		})
		return nil
	})
}
