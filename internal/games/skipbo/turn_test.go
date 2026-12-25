package skipbo

import (
	"errors"
	"slices"
	"testing"
)

func TestNewGameHasNoWinner(t *testing.T) {
	g, _ := New(DefaultConfig(2), 1)
	if g.Winner != NoWinner {
		t.Errorf("Winner = %d, want NoWinner", g.Winner)
	}
}

func TestEmptyingStockWins(t *testing.T) {
	g := fixture()
	g.Players[0].Stock = []Card{4, 2}
	g.Players[0].Hand = []Card{1, 9}
	g.Build[0] = []Card{1}
	g.Players[1].Hand = []Card{5}
	if err := g.Play(0, Source{FromStock, 0}, 0); err != nil || g.Winner != NoWinner {
		t.Fatalf("first stock card: err=%v winner=%d", err, g.Winner)
	}
	g.Build[1] = []Card{1, 2, 3}
	if err := g.Play(0, Source{FromStock, 0}, 1); err != nil {
		t.Fatal(err)
	}
	if g.Winner != 0 {
		t.Fatalf("Winner = %d, want 0", g.Winner)
	}
	// Nothing is accepted after the game ends.
	if err := g.Play(0, Source{FromHand, 0}, 2); !errors.Is(err, ErrGameOver) {
		t.Errorf("Play after win = %v", err)
	}
	if err := g.Discard(0, 0, 0); !errors.Is(err, ErrGameOver) {
		t.Errorf("Discard after win = %v", err)
	}
	if err := g.Pass(1); !errors.Is(err, ErrGameOver) {
		t.Errorf("Pass after win = %v", err)
	}
}

func TestWildAsLastStockCardWins(t *testing.T) {
	g := fixture()
	g.Players[0].Stock = []Card{Wild}
	g.Players[0].Hand = []Card{7}
	if err := g.Play(0, Source{FromStock, 0}, 3); err != nil {
		t.Fatal(err)
	}
	if g.Winner != 0 {
		t.Errorf("Winner = %d, want 0", g.Winner)
	}
}

func TestDrawStopsWhenBothPilesRunOut(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{4}
	g.Players[1].Hand = []Card{5, 6}
	g.Draw = []Card{1}
	if err := g.Discard(0, 0, 0); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(g.Players[1].Hand, []Card{5, 6, 1}) || len(g.Draw) != 0 {
		t.Errorf("hand=%v draw=%d, want [5 6 1] and 0", g.Players[1].Hand, len(g.Draw))
	}
	// Both piles are now empty: the next draw is skipped entirely.
	if err := g.Discard(1, 0, 0); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(g.Players[0].Hand, nil) || len(g.Draw) != 0 {
		t.Errorf("hand=%v draw=%d, want an empty hand and 0", g.Players[0].Hand, len(g.Draw))
	}
}

func TestEmptiedHandWithNothingToDrawMustPass(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{1}
	g.Players[0].Stock = []Card{9, 9}
	g.Players[1].Hand = []Card{5}
	if err := g.Play(0, Source{FromHand, 0}, 0); err != nil {
		t.Fatal(err)
	}
	if len(g.Players[0].Hand) != 0 {
		t.Fatalf("hand = %v, want empty (nothing to draw)", g.Players[0].Hand)
	}
	if err := g.Discard(0, 0, 0); err == nil {
		t.Error("discard with an empty hand succeeded")
	}
	if err := g.Pass(1); !errors.Is(err, ErrNotYourTurn) {
		t.Errorf("Pass out of turn = %v", err)
	}
	if err := g.Pass(0); err != nil || g.Current != 1 {
		t.Errorf("Pass: err=%v current=%d", err, g.Current)
	}
	g.Players[1].Hand = []Card{2}
	if err := g.Pass(1); !errors.Is(err, ErrMustDiscard) {
		t.Errorf("Pass with cards in hand = %v", err)
	}
}

func TestDiscardWithEmptyHandAfterFullTurnIsRefilled(t *testing.T) {
	// Playing every hand card draws a fresh hand, so the turn can still end by discarding.
	g := fixture()
	g.Players[0].Hand = []Card{1, 2}
	g.Draw = []Card{8, 8, 8, 8, 8}
	for range 2 {
		if err := g.Play(0, Source{FromHand, 0}, 0); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.Players[0].Hand) != 5 {
		t.Fatalf("hand = %v, want 5 fresh cards", g.Players[0].Hand)
	}
	if err := g.Discard(0, 0, 1); err != nil {
		t.Fatal(err)
	}
}

// A scripted two-player game that ends when player 1 empties their stock pile.
func TestScriptedGameRunsToAWinner(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{2, 5}
	g.Players[0].Stock = []Card{9, 3, 1}
	g.Players[1].Hand = []Card{3, 7}
	g.Players[1].Stock = []Card{2, 1}

	steps := []struct {
		name string
		do   func() error
	}{
		{"p0 stock 1 -> pile 0", func() error { return g.Play(0, Source{FromStock, 0}, 0) }},
		{"p0 hand 2 -> pile 0", func() error { return g.Play(0, Source{FromHand, 0}, 0) }},
		{"p0 stock 3 -> pile 0", func() error { return g.Play(0, Source{FromStock, 0}, 0) }},
		{"p0 discards 5", func() error { return g.Discard(0, 0, 0) }},
		{"p1 stock 1 -> pile 1", func() error { return g.Play(1, Source{FromStock, 0}, 1) }},
		{"p1 stock 2 -> pile 1 (last stock card)", func() error { return g.Play(1, Source{FromStock, 0}, 1) }},
	}
	for _, s := range steps {
		if err := s.do(); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
	}
	if g.Winner != 1 {
		t.Fatalf("Winner = %d, want 1", g.Winner)
	}
}

func TestFullRoundOfPassesRecyclesBuildPiles(t *testing.T) {
	g := fixture()
	g.Build[0] = []Card{1, 2, 3}
	g.Build[2] = []Card{1, Wild}
	g.Players[0].Stock = []Card{12}
	g.Players[1].Stock = []Card{12}
	if err := g.Pass(0); err != nil {
		t.Fatal(err)
	}
	if len(g.Build[0]) != 3 {
		t.Fatal("build piles must survive until every player has passed")
	}
	if err := g.Pass(1); err != nil {
		t.Fatal(err)
	}
	for i, b := range g.Build {
		if len(b) != 0 {
			t.Errorf("build pile %d = %v, want recycled", i, b)
		}
	}
	// The recycled cards were shuffled into a draw pile and dealt to the next player.
	if got := len(g.Players[g.Current].Hand) + len(g.Draw); got != 5 {
		t.Errorf("next player hand + draw = %d, want the 5 recycled cards", got)
	}
}

func TestPlayingResetsThePassStreak(t *testing.T) {
	g := fixture()
	g.Build[0] = []Card{1}
	g.Players[0].Stock = []Card{12}
	g.Players[1].Stock = []Card{12}
	g.Players[1].Hand = []Card{2}
	if err := g.Pass(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Play(1, Source{FromHand, 0}, 0); err != nil {
		t.Fatal(err)
	}
	g.Players[1].Hand = nil
	if err := g.Pass(1); err != nil {
		t.Fatal(err)
	}
	if len(g.Build[0]) == 0 {
		t.Error("pass streak was not reset by the play in between")
	}
}
