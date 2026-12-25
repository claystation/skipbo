package catalog

import (
	"testing"

	"github.com/claystation/skipbo/internal/protocol"
)

func TestGetFindsSkipbo(t *testing.T) {
	d, ok := Get(protocol.GameSkipbo)
	if !ok || d.ID() != protocol.GameSkipbo {
		t.Fatalf("Get(%q) = %v, %v", protocol.GameSkipbo, d, ok)
	}
}

func TestGetFindsRummikub(t *testing.T) {
	d, ok := Get(protocol.GameRummikub)
	if !ok || d.ID() != protocol.GameRummikub {
		t.Fatalf("Get(%q) = %v, %v", protocol.GameRummikub, d, ok)
	}
}

func TestGetRefusesUnknownAndEmptyIDs(t *testing.T) {
	for _, id := range []string{"", "chess", "SKIPBO", " skipbo", "Rummikub"} {
		if _, ok := Get(id); ok {
			t.Errorf("Get(%q) found a game", id)
		}
	}
}

func TestAllListsEveryGameOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range All() {
		if seen[d.ID()] {
			t.Errorf("%s listed twice", d.ID())
		}
		seen[d.ID()] = true
	}
	if !seen[protocol.GameSkipbo] || !seen[protocol.GameRummikub] {
		t.Errorf("All() = %v, want skipbo and rummikub", seen)
	}
}
