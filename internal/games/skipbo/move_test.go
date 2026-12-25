package skipbo

import (
	"errors"
	"slices"
	"testing"
)

// fixture returns a 2-player game with empty piles and player 0 to move,
// so tests can place exactly the cards they need. Cards are not conserved.
func fixture() *Game {
	g, _ := New(DefaultConfig(2), 1)
	g.Current = 0
	for i := range g.Players {
		g.Players[i] = Player{Discard: make([][]Card, 4)}
	}
	g.Draw, g.Recycle = nil, nil
	return g
}

func TestPlayBuild(t *testing.T) {
	tests := []struct {
		name    string
		build   []Card // pile 0 before the move
		hand    []Card
		stock   []Card
		discard []Card // pile 0 of the player's discards
		from    Source
		want    error
	}{
		{"1 starts a pile", nil, []Card{1}, nil, nil, Source{FromHand, 0}, nil},
		{"wild starts a pile", nil, []Card{Wild}, nil, nil, Source{FromHand, 0}, nil},
		{"2 cannot start a pile", nil, []Card{2}, nil, nil, Source{FromHand, 0}, ErrIllegalPlay},
		{"next number", []Card{1, 2}, []Card{3}, nil, nil, Source{FromHand, 0}, nil},
		{"wild continues", []Card{1, 2}, []Card{Wild}, nil, nil, Source{FromHand, 0}, nil},
		{"same number", []Card{1, 2}, []Card{2}, nil, nil, Source{FromHand, 0}, ErrIllegalPlay},
		{"skipping a number", []Card{1, 2}, []Card{4}, nil, nil, Source{FromHand, 0}, ErrIllegalPlay},
		{"from stock", nil, []Card{5}, []Card{7, 1}, nil, Source{FromStock, 0}, nil},
		{"from discard", nil, []Card{5}, nil, []Card{9, 1}, Source{FromDiscard, 0}, nil},
		{"empty stock", nil, []Card{5}, nil, nil, Source{FromStock, 0}, ErrEmptySource},
		{"empty discard", nil, []Card{5}, nil, nil, Source{FromDiscard, 0}, ErrEmptySource},
		{"bad hand index", nil, []Card{1}, nil, nil, Source{FromHand, 1}, ErrBadSource},
		{"bad discard index", nil, []Card{1}, nil, nil, Source{FromDiscard, 4}, ErrBadSource},
		{"bad source kind", nil, []Card{1}, nil, nil, Source{SourceKind(9), 0}, ErrBadSource},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := fixture()
			g.Build[0] = tc.build
			p := &g.Players[0]
			p.Hand, p.Stock, p.Discard[0] = tc.hand, tc.stock, tc.discard
			err := g.Play(0, tc.from, 0)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			want := len(tc.build)
			if tc.want == nil {
				want++
			}
			if len(g.Build[0]) != want {
				t.Errorf("build pile len = %d, want %d", len(g.Build[0]), want)
			}
		})
	}
}

func TestPlayRemovesTheSourceCard(t *testing.T) {
	g := fixture()
	p := &g.Players[0]
	p.Hand = []Card{5, 1, 7}
	p.Stock = []Card{9, 2}
	g.Build[1] = []Card{1}
	if err := g.Play(0, Source{FromStock, 0}, 1); err != nil {
		t.Fatal(err)
	}
	if err := g.Play(0, Source{FromHand, 1}, 0); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.Stock, []Card{9}) {
		t.Errorf("stock = %v, want [9]", p.Stock)
	}
	if !slices.Equal(p.Hand, []Card{5, 7}) {
		t.Errorf("hand = %v, want [5 7]", p.Hand)
	}
}

func TestPlayTurnAndTargetErrors(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{1}
	g.Players[1].Hand = []Card{1}
	for _, tc := range []struct {
		player, build int
		want          error
	}{
		{1, 0, ErrNotYourTurn},
		{5, 0, ErrBadPlayer},
		{-1, 0, ErrBadPlayer},
		{0, 4, ErrBadTarget},
		{0, -1, ErrBadTarget},
	} {
		if err := g.Play(tc.player, Source{FromHand, 0}, tc.build); !errors.Is(err, tc.want) {
			t.Errorf("Play(%d, build %d) = %v, want %v", tc.player, tc.build, err, tc.want)
		}
	}
}

func TestPileClearsAtTwelve(t *testing.T) {
	g := fixture()
	for v := Card(1); v < MaxValue; v++ {
		g.Build[2] = append(g.Build[2], v)
	}
	g.Players[0].Hand = []Card{Wild, 4}
	if err := g.Play(0, Source{FromHand, 0}, 2); err != nil {
		t.Fatal(err)
	}
	if len(g.Build[2]) != 0 || len(g.Recycle) != MaxValue {
		t.Errorf("build=%d recycle=%d, want 0 and MaxValue", len(g.Build[2]), len(g.Recycle))
	}
	// The cleared pile starts over at 1.
	if err := g.Play(0, Source{FromHand, 0}, 2); !errors.Is(err, ErrIllegalPlay) {
		t.Errorf("4 on an empty pile: %v", err)
	}
}

func TestEmptyHandRefillsMidTurn(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{1}
	g.Draw = []Card{3, 3, 3, 3, 3, 3, 3}
	if err := g.Play(0, Source{FromHand, 0}, 0); err != nil {
		t.Fatal(err)
	}
	if len(g.Players[0].Hand) != 5 || len(g.Draw) != 2 {
		t.Errorf("hand=%d draw=%d, want 5 and 2", len(g.Players[0].Hand), len(g.Draw))
	}
	if g.Current != 0 {
		t.Error("playing must not end the turn")
	}
}

func TestDiscardEndsTurnAndNextPlayerDraws(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{4, 5}
	g.Players[1].Hand = []Card{6}
	g.Draw = []Card{1, 2, 3, 4, 5, 6}
	if err := g.Discard(0, 1, 2); err != nil {
		t.Fatal(err)
	}
	if got := g.Players[0].Discard[2]; !slices.Equal(got, []Card{5}) {
		t.Errorf("discard pile = %v, want [5]", got)
	}
	if !slices.Equal(g.Players[0].Hand, []Card{4}) {
		t.Errorf("hand = %v, want [4]", g.Players[0].Hand)
	}
	if g.Current != 1 || len(g.Players[1].Hand) != 5 {
		t.Errorf("current=%d hand=%d, want 1 and 5", g.Current, len(g.Players[1].Hand))
	}
	// Turn passes around.
	g.Players[1].Hand = []Card{9}
	if err := g.Discard(1, 0, 0); err != nil || g.Current != 0 {
		t.Errorf("wrap-around: err=%v current=%d", err, g.Current)
	}
}

func TestDiscardErrors(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{4}
	for _, tc := range []struct {
		player, hand, pile int
		want               error
	}{
		{1, 0, 0, ErrNotYourTurn},
		{0, 1, 0, ErrBadSource},
		{0, -1, 0, ErrBadSource},
		{0, 0, 4, ErrBadTarget},
		{0, 0, -1, ErrBadTarget},
	} {
		if err := g.Discard(tc.player, tc.hand, tc.pile); !errors.Is(err, tc.want) {
			t.Errorf("Discard%v = %v, want %v", tc, err, tc.want)
		}
	}
	if g.Current != 0 || len(g.Players[0].Hand) != 1 {
		t.Error("failed discards must not change state")
	}
}

func TestMovesConserveCards(t *testing.T) {
	g, _ := New(DefaultConfig(2), 7)
	for i := 0; i < 50; i++ {
		cur := g.Current
		for _, src := range []Source{{FromStock, 0}, {FromHand, 0}} {
			for b := range g.Build {
				if g.Play(cur, src, b) == nil {
					break
				}
			}
		}
		if len(g.Players[g.Current].Hand) == 0 {
			t.Fatalf("turn %d: current player has an empty hand", i)
		}
		if err := g.Discard(g.Current, 0, i%4); err != nil {
			t.Fatal(err)
		}
		if err := g.Validate(); err != nil {
			t.Fatalf("turn %d: %v", i, err)
		}
	}
}

func TestDrawPileRecyclesWhenEmpty(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{1}
	g.Draw = []Card{3, 3}
	g.Recycle = []Card{4, 4, 4, 4, 4}
	if err := g.Play(0, Source{FromHand, 0}, 0); err != nil {
		t.Fatal(err)
	}
	if len(g.Players[0].Hand) != 5 || len(g.Draw) != 2 || len(g.Recycle) != 0 {
		t.Errorf("hand=%d draw=%d recycle=%d, want 5, 2 and 0",
			len(g.Players[0].Hand), len(g.Draw), len(g.Recycle))
	}
}

func TestPeek(t *testing.T) {
	p := Player{Stock: []Card{9, 8}, Hand: []Card{4, 5}, Discard: [][]Card{{1, 2}, nil}}
	tests := []struct {
		src  Source
		want Card
		ok   bool
	}{
		{Source{FromHand, 1}, 5, true},
		{Source{FromStock, 0}, 8, true},
		{Source{FromDiscard, 0}, 2, true},
		{Source{FromDiscard, 1}, 0, false}, // empty
		{Source{FromDiscard, 5}, 0, false},
		{Source{FromHand, -1}, 0, false},
		{Source{SourceKind(9), 0}, 0, false},
	}
	for _, tc := range tests {
		if got, ok := p.Peek(tc.src); got != tc.want || ok != tc.ok {
			t.Errorf("Peek(%+v) = %d, %v; want %d, %v", tc.src, got, ok, tc.want, tc.ok)
		}
	}
}
