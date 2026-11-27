package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestCardBacks(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"b.png": "PNG", "a.SVG": "<svg/>", "notes.txt": "x", ".hidden.png": "x"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	h := New(Config{CardBacksDir: dir}, nil, fstest.MapFS{}, nil)

	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		return w
	}
	if w := get("/card-backs/index.json"); strings.TrimSpace(w.Body.String()) != `["a.SVG","b.png"]` {
		t.Fatalf("index = %q", w.Body.String())
	}
	if w := get("/card-backs/b.png"); w.Code != 200 || w.Body.String() != "PNG" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("b.png: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
	for _, p := range []string{"/card-backs/notes.txt", "/card-backs/.hidden.png", "/card-backs/sub.png", "/card-backs/%2e%2e%2fb.png", "/card-backs/"} {
		if w := get(p); w.Code != 404 {
			t.Errorf("%s: code %d, want 404", p, w.Code)
		}
	}
}

func TestCardBacksMissingDirIsEmpty(t *testing.T) {
	h := New(Config{CardBacksDir: filepath.Join(t.TempDir(), "nope")}, nil, fstest.MapFS{}, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/card-backs/index.json", nil))
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("%d %q", w.Code, w.Body.String())
	}
}

func TestCardBacksSymlinksHeadMethodsAndCache(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret.png")
	if err := os.WriteFile(outside, []byte("SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "real.png"), []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real.png", filepath.Join(dir, "alias.png")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "leak.png")); err != nil {
		t.Fatal(err)
	}
	cb := &cardBacks{dir: dir, ttl: time.Hour}
	h := http.Handler(cb)
	do := func(method, p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, p, nil))
		return w
	}
	if w := do(http.MethodGet, "/card-backs/index.json"); strings.TrimSpace(w.Body.String()) != `["alias.png","real.png"]` {
		t.Fatalf("index = %q", w.Body.String())
	}
	if w := do(http.MethodGet, "/card-backs/alias.png"); w.Code != 200 || w.Body.String() != "PNG" {
		t.Errorf("alias: %d %q", w.Code, w.Body.String())
	}
	if w := do(http.MethodGet, "/card-backs/leak.png"); w.Code != 404 {
		t.Errorf("outside symlink: code %d, want 404", w.Code)
	}
	if w := do(http.MethodHead, "/card-backs/real.png"); w.Code != 200 || w.Body.Len() != 0 {
		t.Errorf("HEAD: %d %q", w.Code, w.Body.String())
	}
	if w := do(http.MethodPost, "/card-backs/real.png"); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: code %d, want 405", w.Code)
	}
	// The listing is cached briefly, then picks up new files.
	if err := os.WriteFile(filepath.Join(dir, "new.png"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if w := do(http.MethodGet, "/card-backs/index.json"); strings.Contains(w.Body.String(), "new.png") {
		t.Errorf("listing not cached: %q", w.Body.String())
	}
	cb.mu.Lock()
	cb.at = time.Time{} // expire the cache without sleeping
	cb.mu.Unlock()
	if w := do(http.MethodGet, "/card-backs/index.json"); !strings.Contains(w.Body.String(), "new.png") {
		t.Errorf("listing not refreshed: %q", w.Body.String())
	}
}
