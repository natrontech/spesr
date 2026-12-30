// Package frontend serves the embedded SvelteKit SPA
package frontend

import (
	"embed"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

// Handler serves the SPA: static assets with precompressed variants, and index.html for every other path
// It returns nil when the build has no index.html, like a backend built before the frontend
func Handler() http.Handler {
	// Sub only fails for an invalid path, and this one is a constant
	root, _ := fs.Sub(distFS, "dist")
	index, err := fs.ReadFile(root, "index.html")
	if err != nil {
		return nil
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")

		// Unknown API paths must not fall back to the SPA shell
		if strings.HasPrefix(p, "api/") || p == "api" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"code":"not_found","message":"Not found"}`)
			return
		}

		if p != "" && p != "index.html" {
			if serveAsset(w, r, root, p) {
				return
			}
		}

		// Everything else is a client-side route
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(index)
	})
}

func serveAsset(w http.ResponseWriter, r *http.Request, root fs.FS, p string) bool {
	info, err := fs.Stat(root, p)
	if err != nil || info.IsDir() {
		return false
	}

	// Hashed build output never changes, everything else is revalidated
	if strings.HasPrefix(p, "_app/immutable/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=300")
	}
	if ct := mime.TypeByExtension(path.Ext(p)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Add("Vary", "Accept-Encoding")

	// Prefer the precompressed sidecars SvelteKit generates
	for _, enc := range acceptedCodings(r.Header.Values("Accept-Encoding")) {
		if _, err := fs.Stat(root, p+enc.ext); err == nil {
			w.Header().Set("Content-Encoding", enc.name)
			p += enc.ext
			break
		}
	}

	// ServeFileFS copies in small pieces, while a whole asset in memory per request would let slow clients use it all up
	http.ServeFileFS(w, r, root, p) // #nosec G703 -- a file of the embedded build
	return true
}
