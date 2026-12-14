package engine

type Game struct {
	Players         []*Player
	CurrentPlayerID string
}

func NewGame(player1, player2 *Player) *Game {
	return &Game{
		Players:         []*Player{player1, player2},
		CurrentPlayerID: player1.ID,
	}
}

func (g *Game) GetCurrentPlayer() *Player {
	for _, player := range g.Players {
		if player.ID == g.CurrentPlayerID {
			return player
		}
	}
	return nil
}

func (g *Game) EndTurn() {
	currentPlayer := g.GetCurrentPlayer()

	if currentPlayer == nil {
		return
	}

	for _, player := range g.Players {
		if player.ID != currentPlayer.ID {
			g.CurrentPlayerID = player.ID
			return
		}
	}
}
