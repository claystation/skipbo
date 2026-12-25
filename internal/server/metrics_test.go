package server

import (
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/claystation/skipbo/internal/room"
)

// statsHub reports fixed statistics; it runs no rooms.
type statsHub struct{ st room.Stats }

func (h statsHub) Connect(Sender) Session { return nil }
func (h statsHub) Stats() room.Stats      { return h.st }

func metricsBody(t *testing.T, st room.Stats) string {
	t.Helper()
	h := New(DefaultConfig(), statsHub{st}, fstest.MapFS{}, slog.New(slog.DiscardHandler)).MetricsHandler()
	return get(t, h, "/metrics").Body.String()
}

func TestMetricsWithZeroGamesListsEveryGameAtZero(t *testing.T) {
	body := metricsBody(t, room.Stats{Games: []room.GameStats{
		{ID: "skipbo"}, {ID: "rummikub"},
	}})
	for _, want := range []string{
		`skipbo_games_active{game="skipbo"} 0` + "\n",
		`skipbo_games_active{game="rummikub"} 0` + "\n",
		`skipbo_games_started_total{game="rummikub"} 0` + "\n",
		`skipbo_games_finished_total{game="skipbo"} 0` + "\n",
		"skipbo_rooms_active 0\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q:\n%s", want, body)
		}
	}
	for _, name := range []string{"skipbo_games_active", "skipbo_games_started_total", "skipbo_games_finished_total"} {
		if n := strings.Count(body, "# HELP "+name+" "); n != 1 {
			t.Errorf("# HELP %s printed %d times", name, n)
		}
		if n := strings.Count(body, "# TYPE "+name+" "); n != 1 {
			t.Errorf("# TYPE %s printed %d times", name, n)
		}
	}
}

func TestMetricsWithOneRunningGame(t *testing.T) {
	body := metricsBody(t, room.Stats{Rooms: 1, GamesStarted: 1, GamesActive: 1, Games: []room.GameStats{
		{ID: "skipbo", Started: 1, Active: 1},
		{ID: "rummikub"},
	}})
	for _, want := range []string{
		"skipbo_rooms_active 1\n",
		`skipbo_games_active{game="skipbo"} 1` + "\n",
		`skipbo_games_active{game="rummikub"} 0` + "\n",
		`skipbo_games_started_total{game="skipbo"} 1` + "\n",
		`skipbo_games_started_total{game="rummikub"} 0` + "\n",
		`skipbo_games_finished_total{game="skipbo"} 0` + "\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q:\n%s", want, body)
		}
	}
	if i, j := strings.Index(body, `game="skipbo"`), strings.Index(body, `game="rummikub"`); i < 0 || j < i {
		t.Errorf("games not in catalog order:\n%s", body)
	}
}
