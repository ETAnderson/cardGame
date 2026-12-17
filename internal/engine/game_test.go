package engine

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestNewGame(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)

	if len(game.Players) != 2 {
		t.Errorf("expected 2 players, got %d", len(game.Players))
	}

	if game.CurrentPlayerID != player1.ID {
		t.Errorf("expected current player ID %q, got %q instead", player1.ID, game.CurrentPlayerID)
	}
}

func TestGetCurrentPlayer(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)

	currentPlayer := game.GetCurrentPlayer()

	if currentPlayer != player1 {
		t.Errorf("expected player1 to be current player")
	}
}

func TestGetCurrentPlayerReturnsNilWhenNotFound(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)
	game.CurrentPlayerID = "nonexistent-player"

	currentPlayer := game.GetCurrentPlayer()

	if currentPlayer != nil {
		t.Errorf("expected nil when current player ID is not found")
	}
}

func TestEndTurn(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)
	game.EndTurn()

	if game.CurrentPlayerID != player2.ID {
		t.Errorf("expected player2 to be active, got %q", game.CurrentPlayerID)
	}

	game.EndTurn()

	if game.CurrentPlayerID != player1.ID {
		t.Errorf("expected player2 to be active, got %q", game.CurrentPlayerID)
	}
}

func TestEndTurnDoesNothingWhenCurrentPlayerNotFound(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)
	game.CurrentPlayerID = "nonexistent-player"

	game.EndTurn()

	if game.CurrentPlayerID != "nonexistent-player" {
		t.Errorf("expected current player ID to remain unchanged, got %q", game.CurrentPlayerID)
	}
}

func TestNewGameStartsFirstPlayerWithOneResource(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)

	if game.GetCurrentPlayer().Resources != 1 {
		t.Errorf("expected first player to start with one resource, got %d", game.GetCurrentPlayer().Resources)
	}

	if game.GetCurrentPlayer().MaxResources != 1 {
		t.Errorf("expected first player to start with one maximum resource, got %d", game.GetCurrentPlayer().MaxResources)
	}
}

func TestSecondPlayerStartsWithOneResource(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)
	game.EndTurn()

	if player2.Resources != 1 {
		t.Errorf("expected second player to start with 1 resource, got %d", player2.Resources)
	}

	if player2.MaxResources != 1 {
		t.Errorf("expected second player's maximum resources to be 1, got %d", player2.MaxResources)
	}
}

func TestEndTurnAdvancesResourcesForBothPlayers(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)

	game.EndTurn()

	game.EndTurn()

	if player1.Resources != 2 {
		t.Errorf("expected player one to have 2 resources, got %d", player1.Resources)
	}

	game.EndTurn()

	if player2.Resources != 2 {
		t.Errorf("expected player two to have 2 resources, got %d", player2.Resources)
	}
}

func TestEndTurnDoesNotExceedResourceCapacity(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)

	for i := 0; i < 20; i++ {
		game.EndTurn()
	}

	if player1.MaxResources != MaxResourceCapacity {
		t.Errorf("expected player one maximum to be %d, got %d", MaxResourceCapacity, player1.MaxResources)
	}

	if player2.MaxResources != MaxResourceCapacity {
		t.Errorf("expected player two maximum to be %d, got %d", MaxResourceCapacity, player2.MaxResources)
	}
}

func TestNewGameDealsStartingHand(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	for i := 0; i < 10; i++ {
		player1.Deck.Cards = append(player1.Deck.Cards,
			Card{Name: fmt.Sprintf("P1 Card %d", i+1)},
		)
		player2.Deck.Cards = append(player2.Deck.Cards,
			Card{Name: fmt.Sprintf("P2 Card %d", i+1)},
		)
	}

	rng := rand.New(rand.NewSource(42))
	NewGame(player1, player2, rng)

	if len(player1.Hand) != StartingHandSize {
		t.Errorf("expected player1 to have %d cards, got %d", StartingHandSize, len(player1.Hand))
	}

	if len(player2.Hand) != StartingHandSize {
		t.Errorf("expected player2 to have %d cards, got %d", StartingHandSize, len(player2.Hand))
	}

	if len(player1.Deck.Cards) != 5 {
		t.Errorf("expected player 1 to have 5 cards remaining, got %d", len(player1.Deck.Cards))
	}

	if len(player2.Deck.Cards) != 5 {
		t.Errorf("expected player 2 to have 5 cards remaining, got %d", len(player2.Deck.Cards))
	}
}

func TestNewGameDealsAvailableCardsWhenDeckIsSmall(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	player1.Deck.Cards = append(player1.Deck.Cards,
		Card{Name: "Card 1"},
		Card{Name: "Card 2"},
		Card{Name: "Card 3"},
	)

	rng := rand.New(rand.NewSource(42))
	NewGame(player1, player2, rng)

	if len(player1.Hand) != 3 {
		t.Errorf("expected player 1 to have 3 cards, got %d", len(player1.Hand))
	}

	if len(player2.Hand) != 0 {
		t.Errorf("expected player 2 to have 0 cards, got %d", len(player2.Hand))
	}
}

func TestNewGameShufflesDecksBeforeDealing(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	for i := 0; i < 10; i++ {
		player1.Deck.Cards = append(player1.Deck.Cards,
			Card{Name: fmt.Sprintf("P1 Card %d", i+1)})
		player2.Deck.Cards = append(player2.Deck.Cards,
			Card{Name: fmt.Sprintf("P2 Card %d", i+1)})
	}

	rng1 := rand.New(rand.NewSource(42))
	rng2 := rand.New(rand.NewSource(42))

	expectedPlayer1Deck := NewDeck(player1.Deck.Cards)
	expectedPlayer2Deck := NewDeck(player2.Deck.Cards)

	expectedPlayer1Deck.Shuffle(rng1)
	expectedPlayer2Deck.Shuffle(rng1)

	NewGame(player1, player2, rng2)

	for i := 0; i < StartingHandSize; i++ {
		if player1.Hand[i] != expectedPlayer1Deck.Cards[i] {
			t.Fatalf("player 1 card %d was not dealt from shuffled deck", i)
		}

		if player2.Hand[i] != expectedPlayer2Deck.Cards[i] {
			t.Fatalf("player 2 card %d was not dealt from shuffled deck", i)
		}
	}
}

func TestEndTurnDrawsCardForIncomingPlayer(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	for i := 0; i < StartingHandSize+1; i++ {
		player1.Deck.Cards = append(player1.Deck.Cards,
			Card{Name: fmt.Sprintf("P1 Card %d", i+1)})

		player2.Deck.Cards = append(player2.Deck.Cards,
			Card{Name: fmt.Sprintf("P2 Card %d", i+1)})
	}

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)

	initialPlayer1HandSize := len(player1.Hand)
	initialPlayer2HandSize := len(player2.Hand)

	game.EndTurn()

	if len(player2.Hand) != initialPlayer2HandSize+1 {
		t.Errorf("expected player 2 to draw one card, hand size went from %d to %d", initialPlayer2HandSize, len(player2.Hand))
	}

	if len(player1.Hand) != initialPlayer1HandSize {
		t.Errorf("expected player 1's hand to remain unchanged, got %d cards", len(player1.Hand))
	}
}
