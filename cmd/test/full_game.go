package main

import (
	"fmt"

	"github.com/claystation/skipbo/internal/models"
)

func stringifyHand(hand *models.Pile) string {
	s := "Hand: ["
	for i := range hand.Cards {
		s += fmt.Sprintf("[%d, %t]", hand.Cards[i].GetValue(), hand.Cards[i].IsSkipbo())
	}
	return s + "]"
}

func printGameState(game *models.Game) {
	fmt.Print("//--------------------------------------------\\\\\n\n")
	fmt.Println("Player 1:")
	fmt.Printf("%v\n", stringifyHand(&game.Players[0].Hand))
	player := game.Players[0]
	fmt.Printf("Stockpile size: %d, card: %d\n\n", player.StockPile.Size(), player.StockPile.Cards[len(player.StockPile.Cards)-1].GetValue())
	fmt.Println("Player 2:")
	player2 := game.Players[1]
	fmt.Printf("Stockpile size: %d, card: %d\n\n", player2.StockPile.Size(), player2.StockPile.Cards[len(player2.StockPile.Cards)-1].GetValue())
	fmt.Printf("%v\n\n", stringifyHand(&player2.Hand))
	fmt.Print("\\\\--------------------------------------------//\n\n")
}

func main() {
	fmt.Println("Simulating full 2 player Skip Bo Game")
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	fmt.Println("// Initial Game State")
	printGameState(&game)
	fmt.Println("Entering Game Loop!")

	for !game.IsGameEnded() {
		player := game.Players[game.Turn]
		fmt.Println("Player ", player.Name, "'s Turn")
		fmt.Printf("%v\n", stringifyHand(&player.Hand))
		fmt.Printf("Stockpile size: %d, card: %d\n\n", player.StockPile.Size(), player.StockPile.Cards[len(player.StockPile.Cards)-1].GetValue())
		fmt.Printf("Winner: %t\n", game.IsGameEnded())

		if !game.IsGameEnded() {
			tryStockpileScorePiles(&game)
		}

		if !game.IsGameEnded() {
			if tryHandScorePiles(&game) {
				continue
			}
			if tryDiscardPiles(&game) {
				continue
			}
			discardCard(&game)
			printGameState(&game)
		}
		// Wait for user input
		// fmt.Print("\n\nPress Enter to continue\n\n")
		// fmt.Scanln()
	}

	fmt.Println("Game ended! Winner: ", game.Winner.Name)
}

func tryStockpileScorePiles(game *models.Game) {
	turn := game.Turn
	stockPileCard, err := game.Players[turn].StockPile.GetLastCard()
	if err != nil {
		fmt.Println("Error getting stockpile card")
	}
	for i := range game.ScorePiles {
		if game.ScorePiles[i].GetLastCardValue() == stockPileCard.GetValue()-1 || stockPileCard.IsSkipbo() {
			fmt.Printf("Player %s played card %d to from Stockpile to Score Pile\n", game.Players[turn].Name, stockPileCard.GetValue())
			game.PlayFromStockpile(turn, i)
			fmt.Printf("Score Pile %d: %d\n", i, game.ScorePiles[i].GetLastCardValue())
			if game.IsGameEnded() {
				return
			}
			tryStockpileScorePiles(game)
			return
		}
	}
}

func tryHandScorePiles(game *models.Game) bool {
	turn := game.Turn
	player := game.Players[turn]
	played := false
	for i := range game.ScorePiles {
		for j := range player.Hand.Cards {
			if player.Hand.Cards[j].GetValue() == game.ScorePiles[i].GetLastCardValue()+1 || player.Hand.Cards[j].IsSkipbo() {
				fmt.Printf("Player %s played card %d to from Hand to Score Pile\n", game.Players[turn].Name, player.Hand.Cards[j].GetValue())
				game.PlayFromHand(turn, j, i)
				played = true
				fmt.Printf("Score Pile %d: %d\n", i, game.ScorePiles[i].GetLastCardValue())
				result := tryHandScorePiles(game)
				if !played {
					played = result
				}
				return played
			}
		}
	}
	return played
}

func tryDiscardPiles(game *models.Game) bool {
	turn := game.Turn
	player := game.Players[turn]
	played := false
	for i := range player.DiscardPile {
		if player.DiscardPile[i].IsEmpty() {
			continue
		}
		for j := range game.ScorePiles {
			if game.ScorePiles[j].GetLastCardValue() == player.DiscardPile[i].Cards[player.DiscardPile[i].Size()-1].GetValue()-1 || player.DiscardPile[i].Cards[player.DiscardPile[i].Size()-1].IsSkipbo() {
				fmt.Printf("Player %s played card %d from Discard Pile to Score Pile %d\n", game.Players[turn].Name, player.DiscardPile[i].Cards[player.DiscardPile[i].Size()-1].GetValue(), j)
				game.PlayFromDiscardPile(turn, i, j)
				played = true
				fmt.Printf("Score Pile %d: %d\n", j, game.ScorePiles[i].GetLastCardValue())
				result := tryDiscardPiles(game)
				if !played {
					played = result
				}
				return result
			}
		}
	}
	return played
}

func discardCard(game *models.Game) {
	turn := game.Turn
	player := game.Players[turn]
	smallestPile := 0
	for i := range player.DiscardPile {
		if player.DiscardPile[i].Size() < player.DiscardPile[smallestPile].Size() {
			smallestPile = i
		}
	}

	// Discard the biggest card
	biggestCard := 0
	for i := range player.Hand.Cards {
		if player.Hand.Cards[i].GetValue() > player.Hand.Cards[biggestCard].GetValue() {
			biggestCard = i
		}
	}
	game.PlayToDiscardPile(turn, biggestCard, smallestPile)

	fmt.Println("Player ", player.Name, " discarded a card")
	for i := range game.ScorePiles {
		fmt.Printf("Score Pile %d: %d\n", i, game.ScorePiles[i].GetLastCardValue())
	}
	fmt.Print("End of turn\n\n")
}
