package engine

type Deck struct {
	Cards []Card
}

func NewDeck(cards []Card) *Deck {
	return &Deck{
		Cards: cards,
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
