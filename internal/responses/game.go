package responses

import "github.com/claystation/skipbo/internal/models"

type Game struct {
	ID         string   `json:"id"`
	Players    []Player `json:"players"`
	ScorePiles []Pile   `json:"scorePiles"`
	Turn       int      `json:"turn"`
	Winner     string   `json:"winner"`
}

func ConvertToResponseGame(g *models.Game) Game {
	players := make([]Player, len(g.Players))
	for i, p := range g.Players {
		discardPiles := make([]Pile, len(p.DiscardPile))
		for j, dp := range p.DiscardPile {
			discardPiles[j] = Pile{
				Cards: convertCards(dp.Cards),
			}
		}
		players[i] = Player{
			Name:          p.Name,
			DiscardPiles:  discardPiles,
			StockPileSize: p.StockPile.Size(),
		}
	}

	scorePiles := make([]Pile, len(g.ScorePiles))
	for i, sp := range g.ScorePiles {
		scorePiles[i] = Pile{
			Cards: convertCards(sp.Cards),
		}
	}

	return Game{
		ID:         g.ID.String(),
		Players:    players,
		ScorePiles: scorePiles,
		Turn:       g.Turn,
		Winner:     getWinnerName(g.Winner),
	}
}

func convertCards(cards []*models.Card) []Card {
	responseCards := make([]Card, len(cards))
	for i, c := range cards {
		responseCards[i] = Card{
			Value:  c.GetValue(),
			SkipBo: c.IsSkipbo(),
		}
	}
	return responseCards
}

func getWinnerName(winner *models.Player) string {
	if winner != nil {
		return winner.Name
	}
	return ""
}

type Player struct {
	Name          string `json:"name"`
	DiscardPiles  []Pile `json:"discardPiles"`
	StockPileSize int    `json:"stockPileSize"`
}

type Pile struct {
	Cards []Card
}

type Card struct {
	Value  int  `json:"value"`
	SkipBo bool `json:"skipBo"`
}
