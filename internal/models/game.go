package models

type PlayerBoard struct {
	StockPileCard Card     `json:"stockPileCard"`
	StockPileSize int      `json:"stockPileSize"`
	DiscardPiles  [][]Card `json:"discardPiles"`
	Name          string   `json:"name"`
}

type Board struct {
	ScorePiles [][]Card `json:"scorePiles"`
	Players    map[int]*PlayerBoard
}

type Game struct {
	Players   []*Player
	Deck      Deck
	ScorePile []CardPile
	Turn      int
	Started   bool
	Winner    *Player
}

func NewGame(players []*Player) *Game {
	g := &Game{
		Players:   players,
		Deck:      *NewDeck(),
		ScorePile: make([]CardPile, 4),
		Turn:      0,
		Started:   false,
	}
	return g
}

func (g *Game) Start() {
	if g.Started || g.Winner != nil {
		return
	}
	for _, player := range g.Players {
		for i := 0; i < 20; i++ {
			if len(g.Deck.Cards.GetCards()) == 0 {
				break
			}
			card := g.Deck.TakeCard()
			player.StockPile.PutCards(card)
		}
		for i := 0; i < 5; i++ {
			if len(g.Deck.Cards.GetCards()) == 0 {
				break
			}
			card := g.Deck.TakeCard()
			player.Hand.PutCards(card)
		}
	}
	g.Started = true
}

func (g *Game) End(winner *Player) {
	if !g.Started || g.Winner != nil {
		return
	}
	g.Winner = winner
	g.Started = false
}

func (g *Game) GetBoard() *Board {
	if !g.Started {
		return nil
	}
	b := &Board{
		// ScorePiles: g.ScorePile,

		Players: map[int]*PlayerBoard{},
	}
	for i, player := range g.Players {
		b.Players[i] = &PlayerBoard{
			StockPileCard: player.StockPile.GetLastCard(),
			StockPileSize: len(player.StockPile.GetCards()),
			// DiscardPiles:  player.DiscardPiles,
			Name: player.Name,
		}
	}
	return b
}

func (g *Game) GetPlayer(playerNumber int) *Player {
	if playerNumber < 1 || playerNumber > len(g.Players) {
		return nil
	}
	return g.Players[playerNumber-1]
}
