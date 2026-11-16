package server

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed placeholder
var placeholderFS embed.FS

// staticOrPlaceholder returns the built frontend, or a placeholder page if it
// has no index.html (frontend not built).
func staticOrPlaceholder(static fs.FS) fs.FS {
	if _, err := fs.Stat(static, "index.html"); err == nil {
		return static
	}
	sub, _ := fs.Sub(placeholderFS, "placeholder")
	return sub
}

// spa serves files from fsys, falling back to index.html for extensionless
// paths so client-side routes survive a refresh. Missing assets still 404.
func spa(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "."
		}
		if info, err := fs.Stat(fsys, name); err == nil && (!info.IsDir() || name == ".") {
			files.ServeHTTP(w, r)
			return
		}
		if path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		files.ServeHTTP(w, r2)
	})
}
