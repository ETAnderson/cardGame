package engine

import "testing"

func TestNewPlayer(t *testing.T) {
	player := NewPlayer()

	if player.Health != 20 {
		t.Errorf("expected Health to be 20 got %d", player.Health)
	}

	if player.Resources != 0 {
		t.Errorf("expected Resources to be 0 got %d", player.Resources)
	}

	if len(player.Hand) != 0 {
		t.Errorf("expected Hand to be 0 got %d", len(player.Hand))
	}

	if len(player.Battlefield) != 0 {
		t.Errorf("expected BattleField to be 0 got %d", len(player.Battlefield))
	}

	if player.ID == "" {
		t.Errorf("expected player ID to not be empty")
	}
}

func TestNewPlayersHaveUniqueIDs(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	if player1.ID == player2.ID {
		t.Errorf("expected unique player IDs, got %q for both players", player1.ID)
	}
}

func TestPlayerCanGainResources(t *testing.T) {
	player := NewPlayer()

	player.GainResources(3)

	if player.Resources != 3 {
		t.Errorf("expected 3 resources, got %d", player.Resources)
	}
}

func TestPlayerCannotExceedMaxResources(t *testing.T) {
	player := NewPlayer()

	player.GainResources(8)
	player.GainResources(5)

	if player.Resources != 10 {
		t.Errorf("expected maximum of 10 resources, got %d", player.Resources)
	}
}

func TestPlayerCannotHaveNegativeResources(t *testing.T) {
	player := NewPlayer()

	player.GainResources(-5)

	if player.Resources < 0 {
		t.Errorf("expected resources to be at least 0, got %d", player.Resources)
	}
}

func TestPlayerCanSpendResources(t *testing.T) {
	player := NewPlayer()

	player.GainResources(5)

	success := player.SpendResources(3)

	if !success {
		t.Errorf("expected SpendResources to succeed")
	}

	if player.Resources != 2 {
		t.Errorf("expected 2 resources remaining, got %d", player.Resources)
	}
}

func TestPlayerCannotSpendMoreResourcesThanAvailable(t *testing.T) {
	player := NewPlayer()

	player.GainResources(3)

	success := player.SpendResources(5)

	if success {
		t.Errorf("expected resource spending to fail")
	}

	if player.Resources != 3 {
		t.Errorf("expected resources to remain at 4, got %d", player.Resources)
	}
}

func TestPlayerCannotSpendNegativeResources(t *testing.T) {
	player := NewPlayer()

	player.GainResources(5)

	success := player.SpendResources(-3)

	if success {
		t.Errorf("expected spending negative resources to fail")
	}

	if player.Resources != 5 {
		t.Errorf("expected resources to remain at 5, got %d instead", player.Resources)
	}
}

func TestPlayerCannotGainNegativeResources(t *testing.T) {
	player := NewPlayer()

	player.GainResources(3)
	player.GainResources(-5)

	if player.Resources != 3 {
		t.Errorf("expected resources to remain at 3, got %d instead", player.Resources)
	}
}

func TestNewPlayerStartsWithOneMaxResource(t *testing.T) {
	player := NewPlayer()

	if player.MaxResources != 1 {
		t.Errorf("expected MaxResources for new player to be 1, got %d", player.MaxResources)
	}
}

func TestPlayerAdvancesResourceCapacity(t *testing.T) {
	player := NewPlayer()

	player.AdvanceResources()

	if player.MaxResources != 2 {
		t.Errorf("expected MaxResources to be 2, got %d", player.MaxResources)
	}

	if player.Resources != 2 {
		t.Errorf("expected Resources to be 2, got %d", player.Resources)
	}
}

func TestPlayerResourceCapacityCannotExceedMaximum(t *testing.T) {
	player := NewPlayer()
	player.MaxResources = MaxResourceCapacity
	player.Resources = MaxResourceCapacity

	player.AdvanceResources()

	if player.MaxResources != MaxResourceCapacity {
		t.Errorf("expected MaxResources to remain %d, got %d",
			MaxResourceCapacity, player.MaxResources)
	}

	if player.Resources != MaxResourceCapacity {
		t.Errorf("expected Resources to remain %d, got %d",
			MaxResourceCapacity, player.Resources)
	}
}

func TestPlayerResourcesRefillAfterSpending(t *testing.T) {
	player := NewPlayer()

	player.AdvanceResources()
	player.SpendResources(1)

	player.AdvanceResources()

	if player.MaxResources != 3 {
		t.Errorf("expected MaxResources to be 3, got %d", player.MaxResources)
	}

	if player.Resources != 3 {
		t.Errorf("expected Resources to be 3, got %d", player.Resources)
	}
}

func TestNewPlayerHasNotTakenFirstTurn(t *testing.T) {
	player := NewPlayer()

	if player.HasTakenFirstTurn {
		t.Errorf("expected new player to have HasTakenFirstTurn set to false")
	}
}

func TestNewPlayerHasEmptyDesk(t *testing.T) {
	player := NewPlayer()

	if player.Deck == nil {
		t.Fatal("expected player to have a deck, got nil")
	}
	if len(player.Deck.Cards) != 0 {
		t.Errorf("expected deck to be empty, got %d cards", len(player.Deck.Cards))
	}
}

func TestPlayersHaveIndependentDecks(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	player1.Deck.Cards = append(player1.Deck.Cards, Card{
		Name: "Test Card",
	})

	if len(player2.Deck.Cards) != 0 {
		t.Errorf("expected player 2's deck to remain empty, got %d cards", len(player2.Deck.Cards))
	}
}

func TestPlayerCanDrawCard(t *testing.T) {
	player := NewPlayer()

	player.Deck.Cards = append(player.Deck.Cards, Card{
		Name: "Test Card",
	})

	success := player.DrawCard()

	if !success {
		t.Fatal("expected card draw to succeed")
	}

	if len(player.Hand) != 1 {
		t.Fatalf("expected hand to contain 1 card, got %d", len(player.Hand))
	}

	if player.Hand[0].Name != "Test Card" {
		t.Errorf("expected Test Card in hand, got %q", player.Hand[0].Name)
	}

	if len(player.Deck.Cards) != 0 {
		t.Errorf("expected deck to be empty, got %d cards", len(player.Deck.Cards))
	}
}

func TestPlayerCannotDrawFromEmptyDeck(t *testing.T) {
	player := NewPlayer()

	success := player.DrawCard()

	if success {
		t.Errorf("expected drawing from an empty deck to fail")
	}

	if len(player.Hand) != 0 {
		t.Errorf("expected hand to remain empty, got %d cards", len(player.Hand))
	}
}

func TestPlayerDrawsCardsInDeckOrder(t *testing.T) {
	player := NewPlayer()

	player.Deck.Cards = append(player.Deck.Cards,
		Card{Name: "Card 1"},
		Card{Name: "Card 2"},
		Card{Name: "Card 3"},
	)

	player.DrawCard()
	player.DrawCard()
	player.DrawCard()

	if len(player.Hand) != 3 {
		t.Fatalf("expected hand to contain 3 cards, got %d", len(player.Hand))
	}

	if player.Hand[0].Name != "Card 1" ||
		player.Hand[1].Name != "Card 2" ||
		player.Hand[2].Name != "Card 3" {
		t.Errorf("cards were not drawn in deck order")
	}
}
