// Package web embeds the built Vue control-room SPA and serves it from the Go
// binary. Build the frontend first (make web-build) so app/dist exists.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:app/dist
var dist embed.FS

// Handler returns an http.Handler serving the embedded SPA. Static assets are
// served directly; unknown paths fall back to index.html for client-side
// routing. ok is false when the build is absent (frontend not built).
func Handler() (handler http.Handler, ok bool) {
	sub, err := fs.Sub(dist, "app/dist")
	if err != nil {
		return nil, false
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil, false
	}
	return &spaHandler{fsys: sub, files: http.FileServer(http.FS(sub))}, true
}

type spaHandler struct {
	fsys  fs.FS
	files http.Handler
}

func (h *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/")
	if p == "" {
		p = "index.html"
	}
	if _, err := fs.Stat(h.fsys, p); err != nil {
		// Unknown path: serve the SPA shell for client-side routing.
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		h.serveIndex(w, r2)
		return
	}
	h.files.ServeHTTP(w, r)
}

func (h *spaHandler) serveIndex(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(h.fsys, "index.html")
	if err != nil {
		http.Error(w, "index not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}
