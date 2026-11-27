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
	"syscall"
	"time"
	"unicode/utf8"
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
// without a restart. Only files directly in the directory are exposed. Symlinks
// are followed only while they stay inside the directory (as Kubernetes volumes
// use them); one pointing outside is ignored.
type cardBacks struct {
	dir    string
	mu     sync.Mutex
	ttl    time.Duration // listing cache lifetime; zero means cardBackListTTL
	at     time.Time
	cached []string
}

// cardBackListTTL bounds how often unauthenticated requests rescan the volume.
const cardBackListTTL = 2 * time.Second

// list returns the sorted image file names in the directory (never nil).
func (c *cardBacks) list() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cached != nil && time.Since(c.at) < c.listTTL() {
		return c.cached
	}
	c.cached, c.at = c.scan(), time.Now()
	return c.cached
}

func (c *cardBacks) listTTL() time.Duration {
	if c.ttl > 0 {
		return c.ttl
	}
	return cardBackListTTL
}

func (c *cardBacks) scan() []string {
	names := []string{}
	root, err := os.OpenRoot(c.dir)
	if err != nil {
		return names
	}
	defer func() { _ = root.Close() }()
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return names
	}
	for _, e := range entries {
		// Listed files must be openable, or the client would pick a dead image.
		if f, ok := openImage(root, e.Name()); ok {
			_ = f.Close()
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// openImage opens name as a direct, regular image file of root. root refuses
// any path, including a symlink target, that leaves the directory.
func openImage(root *os.Root, name string) (*os.File, bool) {
	// A name that is not valid UTF-8 would not survive the JSON listing, so
	// the client could never request it back.
	if name == "" || !utf8.ValidString(name) || name != path.Base(name) || strings.HasPrefix(name, ".") ||
		!cardBackExts[strings.ToLower(filepath.Ext(name))] {
		return nil, false
	}
	// Check the type before opening: opening a FIFO blocks until a writer
	// appears, which would hang the listing (and its lock) or a request.
	if info, err := root.Stat(name); err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	// O_NONBLOCK: if the file is swapped for a FIFO after the Stat above, the
	// open still must not block; the Stat below then rejects it.
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, false
	}
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		_ = f.Close()
		return nil, false
	}
	return f, true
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
	// Only names the listing would return: no separators, dot files,
	// non-images, directories or links that leave the directory.
	root, err := os.OpenRoot(c.dir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = root.Close() }()
	f, ok := openImage(root, name)
	if !ok {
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
