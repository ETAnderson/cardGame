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

func TestPlayCard(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(player1, player2, rng)

	card := Card{
		ID:            "card-1",
		Name:          "Test Card",
		UniversalCost: 2,
		FactionCost:   1,
	}

	player1.Hand = append(player1.Hand, card)
	player1.Resources = 5
	player1.FactionResources = 3

	playedCard, err := game.PlayCard("card-1")

	if err != nil {
		t.Fatalf("expected card to play successfully, got error: %v", err)
	}

	if playedCard.ID != card.ID {
		t.Errorf("expected played card ID %q, got %q", card.ID, playedCard.ID)
	}

	if player1.Resources != 3 {
		t.Errorf("expected 3 universal resources remaining, got %d", player1.Resources)
	}

	if player1.FactionResources != 2 {
		t.Errorf("expected 2 faction resources remaining, got %d", player1.FactionResources)
	}

	if len(player1.Hand) != 0 {
		t.Errorf("expected hand to be empty, got %d cards", len(player1.Hand))
	}
}

func TestPlayCardInsufficientUniversalResources(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	game := NewGame(
		player1,
		player2,
		rand.New(rand.NewSource(42)),
	)

	card := Card{
		ID:            "card-1",
		Name:          "Test Card",
		UniversalCost: 3,
		FactionCost:   1,
	}

	player1.Hand = append(player1.Hand, card)
	player1.Resources = 2
	player1.FactionResources = 3

	playedCard, err := game.PlayCard("card-1")

	if err == nil {
		t.Fatal("expected an error when universal resources are insufficient")
	}

	if playedCard != nil {
		t.Error("expected no card to be returned")
	}

	if len(player1.Hand) != 1 {
		t.Errorf("expected card to remain in hand, got %d cards", len(player1.Hand))
	}

	if player1.Resources != 2 {
		t.Errorf("expected universal resources to remain at 2, got %d", player1.Resources)
	}

	if player1.FactionResources != 3 {
		t.Errorf("expected faction resources to remain at 3, got %d", player1.FactionResources)
	}
}

func TestPlayCardInsufficientFactionResources(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(
		player1,
		player2,
		rng,
	)

	card := Card{
		ID:            "card-1",
		Name:          "Test Card",
		UniversalCost: 2,
		FactionCost:   3,
	}

	player1.Hand = append(player1.Hand, card)
	player1.Resources = 5
	player1.FactionResources = 2

	playedCard, err := game.PlayCard("card-1")

	if err == nil {
		t.Fatal("expected an error when faction resources are insufficient")
	}

	if playedCard != nil {
		t.Error("expected no card to be returned")
	}

	if len(player1.Hand) != 1 {
		t.Errorf("expected card to remain in hand, got %d cards", len(player1.Hand))
	}

	if player1.Resources != 5 {
		t.Errorf("expected universal resources to remain at 5, got %d", player1.Resources)
	}

	if player1.FactionResources != 2 {
		t.Errorf("expected faction resources to remain at 2, got %d", player1.FactionResources)
	}
}

func TestPlayCardNotInHand(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(
		player1,
		player2,
		rng,
	)

	player1.Resources = 5
	player1.FactionResources = 5

	playedCard, err := game.PlayCard("missing-card")

	if err == nil {
		t.Fatal("expected an error when card is not in hand")
	}

	if playedCard != nil {
		t.Error("expected no card to be returned")
	}

	if player1.Resources != 5 {
		t.Errorf("expected universal resources to remain at 5, got %d", player1.Resources)
	}

	if player1.FactionResources != 5 {
		t.Errorf("expected faction resources to remain at 5, got %d", player1.FactionResources)
	}
}

func TestPlayCardOnlyCurrentPlayer(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(
		player1,
		player2,
		rng,
	)

	card := Card{
		ID:            "card-2",
		Name:          "Player 2 Card",
		UniversalCost: 1,
	}

	player2.Hand = append(player2.Hand, card)
	player2.Resources = 5

	playedCard, err := game.PlayCard("card-2")

	if err == nil {
		t.Fatal("expected an error when playing a card belonging to the other player")
	}

	if playedCard != nil {
		t.Error("expected no card to be returned")
	}

	if len(player2.Hand) != 1 {
		t.Errorf("expected player 2's card to remain in hand, got %d cards", len(player2.Hand))
	}

	if player2.Resources != 5 {
		t.Errorf("expected player 2's resources to remain at 5, got %d", player2.Resources)
	}
}

func TestPlayCardWithDuplicateNames(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(
		player1,
		player2,
		rng,
	)

	card1 := Card{
		ID:   "card-1",
		Name: "Fireball",
	}

	card2 := Card{
		ID:   "card-2",
		Name: "Fireball",
	}

	player1.Hand = append(player1.Hand, card1, card2)
	player1.Resources = 5

	playedCard, err := game.PlayCard("card-2")

	if err != nil {
		t.Fatalf("expected card to play successfully, got error: %v", err)
	}

	if playedCard.ID != "card-2" {
		t.Errorf("expected card-2 to be played, got %q", playedCard.ID)
	}

	if len(player1.Hand) != 1 {
		t.Fatalf("expected 1 card remaining in hand, got %d", len(player1.Hand))
	}

	if player1.Hand[0].ID != "card-1" {
		t.Errorf("expected card-1 to remain in hand, got %q", player1.Hand[0].ID)
	}
}

func TestPlayCardWhenCurrentPlayerNotFound(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(
		player1,
		player2,
		rng,
	)

	game.CurrentPlayerID = "invalid-player"

	playedCard, err := game.PlayCard("card-1")

	if err == nil {
		t.Fatal("expected an error when current player is not found")
	}

	if playedCard != nil {
		t.Error("expected no card to be returned")
	}
}

func TestPlayCardAddsCardToPlayedCards(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(
		player1,
		player2,
		rng,
	)

	card := Card{
		ID:            "card-1",
		Name:          "Test Card",
		UniversalCost: 2,
		FactionCost:   1,
	}

	player1.Hand = append(player1.Hand, card)
	player1.Resources = 5
	player1.FactionResources = 3

	_, err := game.PlayCard("card-1")

	if err != nil {
		t.Fatalf("expected card to play successfully, got error: %v", err)
	}

	if len(game.PlayedCards) != 1 {
		t.Fatalf("expected 1 played card, got %d", len(game.PlayedCards))
	}

	if game.PlayedCards[0].ID != "card-1" {
		t.Errorf("expected card-1 in played cards, got %q", game.PlayedCards[0].ID)
	}
}

func TestPlayMultipleCards(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(
		player1,
		player2,
		rng,
	)

	card1 := Card{
		ID:            "card-1",
		Name:          "First Card",
		UniversalCost: 1,
	}

	card2 := Card{
		ID:            "card-2",
		Name:          "Second Card",
		UniversalCost: 2,
	}

	player1.Hand = append(player1.Hand, card1, card2)
	player1.Resources = 5

	_, err := game.PlayCard("card-1")
	if err != nil {
		t.Fatalf("expected first card to play successfully, got error: %v", err)
	}

	_, err = game.PlayCard("card-2")
	if err != nil {
		t.Fatalf("expected second card to play successfully, got error: %v", err)
	}

	if len(game.PlayedCards) != 2 {
		t.Fatalf("expected 2 played cards, got %d", len(game.PlayedCards))
	}

	if game.PlayedCards[0].ID != "card-1" {
		t.Errorf("expected first played card to be card-1, got %q", game.PlayedCards[0].ID)
	}

	if game.PlayedCards[1].ID != "card-2" {
		t.Errorf("expected second played card to be card-2, got %q", game.PlayedCards[1].ID)
	}
}

func TestFailedPlayDoesNotAddCardToPlayedCards(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	rng := rand.New(rand.NewSource(42))
	game := NewGame(
		player1,
		player2,
		rng,
	)

	card := Card{
		ID:            "card-1",
		Name:          "Expensive Card",
		UniversalCost: 5,
	}

	player1.Hand = append(player1.Hand, card)
	player1.Resources = 2

	_, err := game.PlayCard("card-1")

	if err == nil {
		t.Fatal("expected an error when resources are insufficient")
	}

	if len(game.PlayedCards) != 0 {
		t.Errorf("expected no played cards, got %d", len(game.PlayedCards))
	}
}
