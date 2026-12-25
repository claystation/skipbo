package rummikub

import "testing"

func newTestGame(t *testing.T) *Game {
	t.Helper()
	g, err := New(DefaultConfig(2), 1)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestValidateAcceptsDeal(t *testing.T) {
	if err := newTestGame(t).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateCatchesDuplicate(t *testing.T) {
	g := newTestGame(t)
	g.Pool[0] = g.Racks[0][0]
	if err := g.Validate(); err == nil {
		t.Error("duplicate tile not caught")
	}
}

func TestValidateCatchesMissingTile(t *testing.T) {
	g := newTestGame(t)
	g.Pool = g.Pool[:len(g.Pool)-1]
	if err := g.Validate(); err == nil {
		t.Error("missing tile not caught")
	}
}

func TestValidateCatchesBadShape(t *testing.T) {
	g := newTestGame(t)
	g.Opened = g.Opened[:1]
	if err := g.Validate(); err == nil {
		t.Error("missing opened flag not caught")
	}

	g = newTestGame(t)
	g.Current = 2
	if err := g.Validate(); err == nil {
		t.Error("out-of-range current seat not caught")
	}

	g = newTestGame(t)
	g.Pool[0] = Tile(TileCount)
	if err := g.Validate(); err == nil {
		t.Error("invalid tile id not caught")
	}
}
