package server

import (
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/claystation/skipbo/internal/room"
)

func newStatic(static fs.FS) http.Handler {
	return New(DefaultConfig(), newEchoHub(), static, slog.New(slog.DiscardHandler))
}

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestServesBuiltFrontend(t *testing.T) {
	h := newStatic(fstest.MapFS{
		"index.html":    {Data: []byte("<title>app</title>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	})

	tests := []struct {
		path     string
		wantCode int
		wantBody string
	}{
		{"/", 200, "<title>app</title>"},
		{"/assets/app.js", 200, "console.log(1)"},
		{"/dev/gallery", 200, "<title>app</title>"}, // SPA fallback
		{"/assets/missing.js", 404, ""},             // missing asset is a real 404
		{"/assets", 200, "<title>app</title>"},      // directories are not listed
	}
	for _, tc := range tests {
		rec := get(t, h, tc.path)
		if rec.Code != tc.wantCode || !strings.Contains(rec.Body.String(), tc.wantBody) {
			t.Errorf("GET %s = %d %q, want %d containing %q", tc.path, rec.Code, rec.Body.String(), tc.wantCode, tc.wantBody)
		}
	}
}

func TestPlaceholderWhenFrontendNotBuilt(t *testing.T) {
	rec := get(t, newStatic(fstest.MapFS{".gitkeep": {}}), "/")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Skip-Bo") {
		t.Fatalf("got %d %q, want placeholder page", rec.Code, rec.Body.String())
	}
}

func TestRejectsNonGet(t *testing.T) {
	h := newStatic(fstest.MapFS{"index.html": {Data: []byte("x")}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST / = %d, want 405", rec.Code)
	}
}

func TestHealthz(t *testing.T) {
	rec := get(t, newStatic(fstest.MapFS{}), "/healthz")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestMetrics(t *testing.T) {
	mgr := room.NewManager(slog.New(slog.DiscardHandler), room.DefaultConfig())
	t.Cleanup(mgr.Close)
	h := New(DefaultConfig(), RoomHub(mgr), fstest.MapFS{}, slog.New(slog.DiscardHandler))
	if rec := get(t, h, "/metrics"); rec.Code != http.StatusNotFound {
		t.Fatalf("public /metrics = %d, want 404", rec.Code)
	}
	mh := New(DefaultConfig(), RoomHub(mgr), fstest.MapFS{}, slog.New(slog.DiscardHandler)).MetricsHandler()
	rec := get(t, mh, "/metrics")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain") {
		t.Fatalf("got %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	for _, want := range []string{
		"skipbo_connections_active 0\n",
		"skipbo_rooms_active 0\n",
		`skipbo_games_active{game="skipbo"} 0` + "\n",
		"# TYPE skipbo_games_started_total counter\n",
		`skipbo_games_finished_total{game="skipbo"} 0` + "\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics missing %q:\n%s", want, body)
		}
	}

	post := httptest.NewRecorder()
	mh.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/metrics", nil))
	if post.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /metrics = %d, want 405", post.Code)
	}
}
