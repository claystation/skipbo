// Package server hosts the HTTP and WebSocket endpoints.
package server

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"sync"

	"github.com/claystation/skipbo/internal/protocol"
	"github.com/claystation/skipbo/internal/room"
)

// Sender delivers server messages to one connection. Send never blocks; Close
// ends the connection without waiting for the peer.
type Sender = room.Sender

// Session handles one connection's decoded messages. Handle is called from the
// connection's read loop, one message at a time; Close is called once when the
// connection ends.
type Session interface {
	Handle(msg protocol.ClientMessage)
	Close()
}

// Hub creates a Session for each new connection and reports the statistics
// that /metrics exposes.
type Hub interface {
	Connect(Sender) Session
	Stats() room.Stats
}

// Server serves the WebSocket endpoint, /healthz and the embedded frontend.
// /metrics is not on this handler; see MetricsHandler.
type Server struct {
	cfg     Config
	hub     Hub
	log     *slog.Logger
	mux     *http.ServeMux
	wg      sync.WaitGroup // running connection handlers
	mu      sync.Mutex
	conn    map[*client]struct{}
	pending int // admitted but not yet registered
	shut    bool
}

// New returns a Server. static is the built frontend; if it has no index.html
// a placeholder page is served instead.
func New(cfg Config, hub Hub, static fs.FS, log *slog.Logger) *Server {
	cfg = cfg.withDefaults()
	s := &Server{cfg: cfg, hub: hub, log: log, mux: http.NewServeMux(), conn: map[*client]struct{}{}}
	s.mux.HandleFunc("/ws", s.serveWS)
	s.mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	// Not served here (see MetricsHandler); a 404 beats the SPA fallback's 200 HTML,
	// so a scraper still pointed at the public port fails loudly.
	s.mux.HandleFunc("/metrics", http.NotFound)
	if cfg.CardBacksDir != "" {
		s.mux.Handle(cardBackPrefix, &cardBacks{dir: cfg.CardBacksDir})
	}
	s.mux.Handle("/", spa(staticOrPlaceholder(static)))
	return s
}

// MetricsHandler returns the handler for /metrics. It is deliberately not part
// of ServeHTTP, so the public listener never exposes it; serve it on a separate,
// private listener (the -metrics-addr flag).
func (s *Server) MetricsHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", s.serveMetrics)
	return mux
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

// Shutdown refuses new WebSockets, closes the open ones with "going away" and
// waits for their handlers to finish or ctx to expire. Call it after
// http.Server.Shutdown, which does not track upgraded connections.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	s.shut = true
	for c := range s.conn {
		c.shutdown()
	}
	s.mu.Unlock()

	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// admit reserves a connection slot, or returns the HTTP status to refuse with.
func (s *Server) admit() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.shut || s.cfg.MaxConns > 0 && len(s.conn)+s.pending >= s.cfg.MaxConns {
		return http.StatusServiceUnavailable
	}
	s.pending++
	s.wg.Add(1)
	return 0
}

// register turns a reserved slot into a tracked connection, or reports false
// if the server started shutting down in the meantime.
func (s *Server) register(c *client) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending--
	if s.shut {
		return false
	}
	s.conn[c] = struct{}{}
	return true
}

// release frees the slot of a connection that has ended. A nil c means the
// upgrade failed before a client existed, so the reservation made by admit is
// still pending and is given back here; register has already returned it
// otherwise.
func (s *Server) release(c *client) {
	s.mu.Lock()
	if c == nil {
		s.pending--
	} else {
		delete(s.conn, c) // no-op if c was never registered
	}
	s.mu.Unlock()
	s.wg.Done()
}
