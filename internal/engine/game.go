package engine

type Game struct {
	Players         []*Player
	CurrentPlayerID string
}

func NewGame(player1, player2 *Player) *Game {
	game := &Game{
		Players:         []*Player{player1, player2},
		CurrentPlayerID: player1.ID,
	}

	player1.Resources = player1.MaxResources
	player1.HasTakenFirstTurn = true

	return game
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

			if !player.HasTakenFirstTurn {
				player.Resources = player.MaxResources
				player.HasTakenFirstTurn = true
			} else {
				player.AdvanceResources()
			}

			return
		}
	}
}
