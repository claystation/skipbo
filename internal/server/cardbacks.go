package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// cardBackPrefix is where the operator's own card-back images are served.
const cardBackPrefix = "/card-backs/"

// cardBackExts are the image types offered as card backs (lowercase).
var cardBackExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".webp": true,
	".gif": true, ".avif": true, ".svg": true,
}

// cardBacks serves images from dir as card backs: GET /card-backs/index.json
// lists the file names and GET /card-backs/<name> returns one. The directory
// is read on every request, so images can be added or removed without a
// restart. Only direct, regular image files are exposed.
type cardBacks struct{ dir string }

// list returns the sorted image file names in the directory (never nil).
func (c cardBacks) list() []string {
	names := []string{}
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return names
	}
	for _, e := range entries {
		if !cardBackExts[strings.ToLower(filepath.Ext(e.Name()))] || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		// Stat follows symlinks, which Docker/Kubernetes volumes often use.
		if info, err := os.Stat(filepath.Join(c.dir, e.Name())); err == nil && info.Mode().IsRegular() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

func (c cardBacks) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, cardBackPrefix)
	if name == "index.json" {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-cache")
		_ = json.NewEncoder(w).Encode(c.list())
		return
	}
	// Serve only names that the listing itself would return: this rules out
	// path separators, dot files, non-images and anything else in the volume.
	if name == "" || name != path.Base(name) {
		http.NotFound(w, r)
		return
	}
	found := false
	for _, n := range c.list() {
		if n == name {
			found = true
			break
		}
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(c.dir, name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	// Operator-supplied files: stop a directly opened SVG from running script
	// on our origin, and revalidate so a replaced image shows up promptly.
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, name, info.ModTime(), f)
}
