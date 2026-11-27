package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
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
// is rescanned at most every cardBackListTTL, so images can be added or removed
// without a restart. Only files directly in the directory are exposed; a
// symlink inside it is followed (volumes often use them), so link only to files
// you are happy to publish.
type cardBacks struct {
	dir    string
	mu     sync.Mutex
	at     time.Time
	cached []string
}

// cardBackListTTL bounds how often unauthenticated requests rescan the volume.
const cardBackListTTL = 2 * time.Second

// list returns the sorted image file names in the directory (never nil).
func (c *cardBacks) list() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cached != nil && time.Since(c.at) < cardBackListTTL {
		return c.cached
	}
	c.cached, c.at = c.scan(), time.Now()
	return c.cached
}

func (c *cardBacks) scan() []string {
	names := []string{}
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return names
	}
	for _, e := range entries {
		if c.allowed(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// allowed reports whether name is a direct, regular, readable image file in the
// directory. It stats only that one file, so serving does not scan the volume.
func (c *cardBacks) allowed(name string) bool {
	if name == "" || name != path.Base(name) || strings.HasPrefix(name, ".") ||
		!cardBackExts[strings.ToLower(filepath.Ext(name))] {
		return false
	}
	p := filepath.Join(c.dir, name)
	// Stat follows symlinks, which Docker/Kubernetes volumes often use.
	info, err := os.Stat(p)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	// Listed files must be openable, or the client would pick a dead image.
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

func (c *cardBacks) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	if !c.allowed(name) {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(c.dir, name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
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
