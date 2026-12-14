package engine

import "testing"

func TestNewPlayer(t *testing.T) {
	player := NewPlayer()

	if player.Health != 20 {
		t.Errorf("expected Health to be 20 got %d", player.Health)
	}

	if player.Resources != 0 {
		t.Errorf("expected Resources to be 0 got %d", player.Resources)
	}

	if len(player.Hand) != 0 {
		t.Errorf("expected Hand to be 0 got %d", len(player.Hand))
	}

	if len(player.Battlefield) != 0 {
		t.Errorf("expected BattleField to be 0 got %d", len(player.Battlefield))
	}

	if player.ID == "" {
		t.Errorf("expected player ID to not be empty")
	}
}
