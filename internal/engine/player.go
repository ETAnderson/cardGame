package engine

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

func NewPlayer() *Player {
	return &Player{
		ID:          "player-1",
		Health:      20,
		Resources:   0,
		Hand:        []Card{},
		Battlefield: []Card{},
	}
}
