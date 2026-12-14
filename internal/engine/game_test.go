package engine

import "testing"

func TestNewGame(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	game := NewGame(player1, player2)

	if len(game.Players) != 2 {
		t.Errorf("expected 2 players, got %d", len(game.Players))
	}

	if game.CurrentPlayerID != player1.ID {
		t.Errorf("expected current player ID %q, got %q instead", player1.ID, game.CurrentPlayerID)
	}
}

func TestGetCurrentPlayer(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	game := NewGame(player1, player2)

	currentPlayer := game.GetCurrentPlayer()

	if currentPlayer != player1 {
		t.Errorf("expected player1 to be current player")
	}
}

func TestGetCurrentPlayerReturnsNilWhenNotFound(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	game := NewGame(player1, player2)
	game.CurrentPlayerID = "nonexistent-player"

	currentPlayer := game.GetCurrentPlayer()

	if currentPlayer != nil {
		t.Errorf("expected nil when current player ID is not found")
	}
}

func TestEndTurn(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	game := NewGame(player1, player2)
	game.EndTurn()

	if game.CurrentPlayerID != player2.ID {
		t.Errorf("expected player2 to be active, got %q", game.CurrentPlayerID)
	}

	game.EndTurn()

	if game.CurrentPlayerID != player1.ID {
		t.Errorf("expected player2 to be active, got %q", game.CurrentPlayerID)
	}
}

func TestEndTurnDoesNothingWhenCurrentPlayerNotFound(t *testing.T) {
	player1 := NewPlayer()
	player2 := NewPlayer()

	game := NewGame(player1, player2)
	game.CurrentPlayerID = "nonexistent-player"

	game.EndTurn()

	if game.CurrentPlayerID != "nonexistent-player" {
		t.Errorf("expected current player ID to remain unchanged, got %q", game.CurrentPlayerID)
	}
}
