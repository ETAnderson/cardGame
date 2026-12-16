package engine

import "math/rand"

type Deck struct {
	Cards []Card
}

func NewDeck(cards []Card) *Deck {
	deckCards := make([]Card, len(cards))
	copy(deckCards, cards)
	return &Deck{
		Cards: deckCards,
	}
}

func (d *Deck) Draw() *Card {
	if len(d.Cards) == 0 {
		return nil
	}
	card := d.Cards[0]
	d.Cards = d.Cards[1:]

	return &card
}

func (d *Deck) Shuffle(rng *rand.Rand) {
	rng.Shuffle(len(d.Cards), func(i, j int) {
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	})
}
