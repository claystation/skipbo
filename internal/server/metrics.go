package server

import (
	"fmt"
	"net/http"

	"github.com/claystation/skipbo/internal/room"
)

// serveMetrics writes counters and gauges in the Prometheus text format.
// It carries no per-room or per-player data and is unauthenticated, so it is
// served only by MetricsHandler on the private -metrics-addr listener.
func (s *Server) serveMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	conns := len(s.conn)
	s.mu.Unlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	metric := func(name, kind, help string, v any) {
		_, _ = fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n%s %v\n", name, help, name, kind, name, v)
	}
	metric("skipbo_connections_active", "gauge", "Open WebSocket connections.", conns)
	st := s.hub.Stats()
	metric("skipbo_rooms_active", "gauge", "Open rooms.", st.Rooms)
	// Per-game counters carry a game label and list every known game, also at 0.
	perGame := func(name, kind, help string, v func(room.GameStats) any) {
		_, _ = fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n", name, help, name, kind)
		for _, g := range st.Games {
			_, _ = fmt.Fprintf(w, "%s{game=%q} %v\n", name, g.ID, v(g))
		}
	}
	perGame("skipbo_games_active", "gauge", "Games in progress (dealt, not finished or abandoned).",
		func(g room.GameStats) any { return g.Active })
	perGame("skipbo_games_started_total", "counter", "Games started since the process began.",
		func(g room.GameStats) any { return g.Started })
	perGame("skipbo_games_finished_total", "counter", "Games that ended with a winner since the process began.",
		func(g room.GameStats) any { return g.Finished })
}
