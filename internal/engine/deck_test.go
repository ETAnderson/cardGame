package engine

import "testing"

func TestNewDeck(t *testing.T) {
	cards := []Card{
		{Name: "Card 1"},
		{Name: "Card 2"},
		{Name: "Card 3"},
	}

	deck := NewDeck(cards)

	if len(deck.Cards) != 3 {
		t.Errorf("expected deck to get three cards, got %d", len(deck.Cards))
	}
}

func TestNewDeckWithNoCards(t *testing.T) {
	deck := NewDeck([]Card{})

	if len(deck.Cards) != 0 {
		t.Errorf("expected empty deck, got %d cards", len(deck.Cards))
	}
}

func TestDeckDraw(t *testing.T) {
	cards := []Card{
		{Name: "Card 1"},
		{Name: "Card 2"},
		{Name: "Card 3"},
	}

	deck := NewDeck(cards)

	drawnCard := deck.Draw()

	if drawnCard == nil {
		t.Fatal("expected to draw a card, got nil")
	}

	if drawnCard.Name != "Card 1" {
		t.Errorf("expected Card 1, got %q", drawnCard.Name)
	}

	if len(deck.Cards) != 2 {
		t.Errorf("expected 2 cards remaining, got %d", len(deck.Cards))
	}
}
