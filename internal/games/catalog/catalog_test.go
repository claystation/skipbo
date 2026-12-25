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

func TestGetRefusesUnknownAndEmptyIDs(t *testing.T) {
	for _, id := range []string{"", "rummikub", "SKIPBO", " skipbo"} {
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
	if !seen[protocol.GameSkipbo] {
		t.Errorf("All() = %v, want skipbo", seen)
	}
}
