package engine

import (
	"fmt"
	"sync/atomic"
)

const MaxResourceCapacity = 10

type Player struct {
	ID                string
	Health            int
	Resources         int
	MaxResources      int
	Deck              *Deck
	Hand              []Card
	Battlefield       []Card
	HasTakenFirstTurn bool
	FactionResources  int
}

type Card struct {
	ID            string
	Name          string
	UniversalCost int
	FactionCost   int
}

var playerIDCounter atomic.Uint64

func NewPlayer() *Player {
	return &Player{
		ID:           fmt.Sprintf("player-%d", playerIDCounter.Add(1)),
		Health:       20,
		Resources:    0,
		MaxResources: 1,
		Deck:         NewDeck([]Card{}),
		Hand:         []Card{},
		Battlefield:  []Card{},
	}
}

func (p *Player) GainResources(amount int) {
	if amount < 0 {
		return
	}

	p.Resources += amount

	if p.Resources > MaxResourceCapacity {
		p.Resources = MaxResourceCapacity
	}

	if p.Resources < 0 {
		p.Resources = 0
	}
}

func (p *Player) SpendResources(amount int) bool {
	if amount < 0 || amount > p.Resources {
		return false
	}

	p.Resources -= amount
	return true
}

func (p *Player) AdvanceResources() {
	if p.MaxResources < MaxResourceCapacity {
		p.MaxResources++
	}

	p.Resources = p.MaxResources
}

func (p *Player) DrawCard() bool {
	card := p.Deck.Draw()

	if card == nil {
		return false
	}

	p.Hand = append(p.Hand, *card)

	return true
}
