package engine

import (
	"errors"
	"math/rand"
)

type Game struct {
	Players         []*Player
	CurrentPlayerID string
	PlayedCards     []Card
}

const StartingHandSize = 5

func NewGame(player1, player2 *Player, rng *rand.Rand) *Game {
	game := &Game{
		Players:         []*Player{player1, player2},
		CurrentPlayerID: player1.ID,
	}

	player1.Resources = player1.MaxResources
	player1.HasTakenFirstTurn = true

	player1.Deck.Shuffle(rng)
	player2.Deck.Shuffle(rng)

	for i := 0; i < StartingHandSize; i++ {
		player1.DrawCard()
		player2.DrawCard()
	}

	return game
}

func (g *Game) GetCurrentPlayer() *Player {
	for _, player := range g.Players {
		if player.ID == g.CurrentPlayerID {
			return player
		}
	}
	return nil
}

func (g *Game) EndTurn() {
	currentPlayer := g.GetCurrentPlayer()

	if currentPlayer == nil {
		return
	}

	for _, player := range g.Players {
		if player.ID != currentPlayer.ID {
			g.CurrentPlayerID = player.ID

			if !player.HasTakenFirstTurn {
				player.Resources = player.MaxResources
				player.HasTakenFirstTurn = true
			} else {
				player.AdvanceResources()
			}

			player.DrawCard()

			return
		}
	}
}

func (g *Game) PlayCard(cardID string) (*Card, error) {
	player := g.GetCurrentPlayer()

	if player == nil {
		return nil, errors.New("current player not found")
	}

	for i, card := range player.Hand {
		if card.ID == cardID {
			if player.Resources < card.UniversalCost {
				return nil, errors.New("not enough universal resources")
			}

			if player.FactionResources < card.FactionCost {
				return nil, errors.New("not enough faction resources")
			}

			player.Resources -= card.UniversalCost
			player.FactionResources -= card.FactionCost

			player.Hand = append(player.Hand[:i], player.Hand[i+1:]...)

			g.PlayedCards = append(g.PlayedCards, card)

			return &card, nil
		}
	}

	return nil, errors.New("card not found in hand")
}
