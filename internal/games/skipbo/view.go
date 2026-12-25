package skipbo

import "github.com/claystation/skipbo/internal/protocol"

// View is one player's redacted snapshot of the game. It is the only state
// that may be sent to a client: it never contains other players' hands, the
// order of the draw pile, or the hidden cards of any stock pile.
// Its JSON shape is shared with the protocol spec.
type View struct {
	Game    string       `json:"game"`    // always "skipbo"
	You     int          `json:"you"`     // viewer's seat, or -1 for a spectator
	Players []PlayerView `json:"players"` // indexed by seat
	// Build holds the height of each build pile, which is also its current top
	// number (0 = empty): wilds count as the number they stand for.
	Build     []int `json:"build"`
	DrawCount int   `json:"drawCount"`
	Current   int   `json:"current"`
	Winner    *int  `json:"winner"` // null while the game is running
	// Result is the stats and awards recap; null until the game has a winner.
	Result *Result `json:"result"`
}

// PlayerView is what everyone may see of a player.
type PlayerView struct {
	StockCount int      `json:"stockCount"`
	StockTop   *Card    `json:"stockTop"` // null when the stock is empty
	HandCount  int      `json:"handCount"`
	Hand       []Card   `json:"hand"`    // own view: the cards (possibly []); everyone else's: null
	Discard    [][]Card `json:"discard"` // bottom to top, public
}

// ViewFor returns the redacted view for the player in the given seat. An
// out-of-range seat (use -1) yields a spectator view with no hand.
// The view shares no memory with the game.
func (g *Game) ViewFor(seat int) View {
	v := View{
		Game:      protocol.GameSkipbo,
		You:       -1,
		Players:   make([]PlayerView, len(g.Players)),
		Build:     make([]int, len(g.Build)),
		DrawCount: len(g.Draw) + len(g.Recycle), // recycled cards are reshuffled into the draw pile when it runs out
		Current:   g.Current,
	}
	if seat >= 0 && seat < len(g.Players) {
		v.You = seat
	}
	if g.Winner != NoWinner {
		w := g.Winner
		v.Winner = &w
		v.Result = g.Result()
	}
	for i, pile := range g.Build {
		v.Build[i] = len(pile)
	}
	for i, p := range g.Players {
		pv := PlayerView{
			StockCount: len(p.Stock),
			HandCount:  len(p.Hand),
			Discard:    make([][]Card, len(p.Discard)),
		}
		if n := len(p.Stock); n > 0 {
			top := p.Stock[n-1]
			pv.StockTop = &top
		}
		for j, d := range p.Discard {
			pv.Discard[j] = append([]Card{}, d...) // non-nil: empty piles marshal as [], not null
		}
		if i == v.You {
			pv.Hand = append([]Card{}, p.Hand...)
		}
		v.Players[i] = pv
	}
	return v
}
