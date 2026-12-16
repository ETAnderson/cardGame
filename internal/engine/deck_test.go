package engine

import (
	"math/rand"
	"testing"
)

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

func TestDeckDrawWhenEmpty(t *testing.T) {
	deck := NewDeck([]Card{})

	drawnCard := deck.Draw()

	if drawnCard != nil {
		t.Errorf("expected nil when drawing from an empty deck, got %q", drawnCard.Name)
	}
}

func TestDeskShuffle(t *testing.T) {
	cards := []Card{
		{Name: "Card 1"},
		{Name: "Card 2"},
		{Name: "Card 3"},
		{Name: "Card 4"},
		{Name: "Card 5"},
	}

	deck := NewDeck(cards)

	originalCards := make([]Card, len(deck.Cards))
	copy(originalCards, deck.Cards)

	rng := rand.New(rand.NewSource(42))
	deck.Shuffle(rng)

	if len(deck.Cards) != len(originalCards) {
		t.Errorf("expected deck to contain %d cards after shuffle, got %d", len(originalCards), len(deck.Cards))
	}

	for _, originalCard := range originalCards {
		found := false

		for _, shuffledCard := range deck.Cards {
			if originalCard == shuffledCard {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("card %q was missing after shuffle", originalCard.Name)
		}
	}

}

func TestNewDeckCopiesCards(t *testing.T) {
	cards := []Card{
		{Name: "Card 1"},
		{Name: "Card 2"},
	}

	deck := NewDeck(cards)

	cards[0].Name = "Changed"

	if deck.Cards[0].Name != "Card 1" {
		t.Errorf("expected deck to retain Card 1, got %q", deck.Cards[0].Name)
	}
}

func TestDeckShuffleIsDeterministic(t *testing.T) {
	cards := []Card{
		{Name: "Card 1"},
		{Name: "Card 2"},
		{Name: "Card 3"},
		{Name: "Card 4"},
		{Name: "Card 5"},
	}

	deck1 := NewDeck(cards)
	deck2 := NewDeck(cards)

	rng1 := rand.New(rand.NewSource(42))
	rng2 := rand.New(rand.NewSource(42))

	deck1.Shuffle(rng1)
	deck2.Shuffle(rng2)

	for i := range deck1.Cards {
		if deck1.Cards[i] != deck2.Cards[i] {
			t.Fatal("expected identical seeds to produce identical shuffles")
		}
	}
}
