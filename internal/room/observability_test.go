package room

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/claystation/skipbo/internal/games/skipbo"
	"github.com/claystation/skipbo/internal/protocol"
)

func TestGamesActiveCountsRunningGamesAndDropsAbandonedOnes(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	if st := m.Stats(); st.GamesActive != 0 {
		t.Fatalf("lobby counted as a game: %+v", st)
	}
	ps[0].do(protocol.StartGame, "", "")
	if st := m.Stats(); st.GamesStarted != 1 || st.GamesActive != 1 {
		t.Fatalf("after start: %+v", st)
	}
	m.Close() // stopping the room abandons the unfinished game
	if st := m.Stats(); st.GamesActive != 0 || st.GamesFinished != 0 {
		t.Errorf("after abandon: %+v", st)
	}
}

func TestRoomLogsCreationBeforeClosingWithAReason(t *testing.T) {
	var buf bytes.Buffer
	m := NewManager(slog.New(slog.NewJSONHandler(&buf, nil)), DefaultConfig())
	_, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].do(protocol.StartGame, "", "")
	m.Close()
	out := buf.String()
	created, closed := strings.Index(out, `"room created"`), strings.Index(out, `"room closed"`)
	if created < 0 || closed < created {
		t.Fatalf("want created before closed:\n%s", out)
	}
	if !strings.Contains(out, `"reason":"shutdown"`) {
		t.Errorf("close reason missing:\n%s", out)
	}
}

func TestStatsListEveryCatalogGameInOrder(t *testing.T) {
	m := newManager(t)
	st := m.Stats()
	if len(st.Games) == 0 || st.Games[0].ID != protocol.GameSkipbo {
		t.Fatalf("Games = %+v, want skipbo first", st.Games)
	}
	for _, g := range st.Games {
		if g.Started != 0 || g.Finished != 0 || g.Active != 0 {
			t.Errorf("idle %s counted: %+v", g.ID, g)
		}
	}
}

func TestPerGameCountsFollowTheRoomsGame(t *testing.T) {
	m := newManager(t)
	_, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].do(protocol.StartGame, "", "")
	st := m.Stats()
	if g := st.Games[0]; g.ID != protocol.GameSkipbo || g.Started != 1 || g.Active != 1 {
		t.Errorf("skipbo counts = %+v", g)
	}
	for _, g := range st.Games[1:] {
		if g.Started != 0 || g.Active != 0 {
			t.Errorf("%s counted a skipbo game: %+v", g.ID, g)
		}
	}
}

// A room whose game id the catalog does not know counts on its own and never panics.
func TestRoomOfUnknownGameDoesNotPanic(t *testing.T) {
	m := newManager(t)
	r := newRoom(m, "ZZZZZ", fakeDef{})
	r.counts.started.Add(1) // the counters must exist
	r.endGame()
	if st := m.Stats(); st.GamesStarted != 0 {
		t.Errorf("unknown game leaked into the catalog counts: %+v", st)
	}
}

func TestGameStartAndFinishLogsNameTheGame(t *testing.T) {
	var buf bytes.Buffer
	m := NewManager(slog.New(slog.NewJSONHandler(&buf, nil)), DefaultConfig())
	code, ps := newLobby(t, m, "Ada", "Bo")
	ps[0].do(protocol.StartGame, "", "")
	r := m.find(code)
	r.exec(func() { r.game = skipbo.Wrap(riggedGame([]skipbo.Card{1}, []skipbo.Card{12, 2}, nil)) })
	ps[0].s.Handle(playMsg("stock", 0, 0)) // Ada wins
	m.Close()
	for _, msg := range []string{"game started", "game finished"} {
		found := false
		for line := range strings.Lines(buf.String()) {
			if strings.Contains(line, `"`+msg+`"`) {
				found = strings.Contains(line, `"game":"skipbo"`)
			}
		}
		if !found {
			t.Errorf("no %q line that names the game:\n%s", msg, buf.String())
		}
	}
}
