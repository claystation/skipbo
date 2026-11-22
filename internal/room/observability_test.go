package room

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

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
