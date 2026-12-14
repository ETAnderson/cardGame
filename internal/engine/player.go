package engine

import (
	"fmt"
	"sync/atomic"
)

type Player struct {
	ID          string
	Health      int
	Resources   int
	Hand        []Card
	Battlefield []Card
}

type Card struct {
	Name string
}

var playerIDCounter atomic.Uint64

func NewPlayer() *Player {
	return &Player{
		ID:          fmt.Sprintf("player-%d", playerIDCounter.Add(1)),
		Health:      20,
		Resources:   0,
		Hand:        []Card{},
		Battlefield: []Card{},
	}
}
