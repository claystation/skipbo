package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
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
