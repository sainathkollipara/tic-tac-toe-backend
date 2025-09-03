package store

import (
	"testing"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/game"
)

func TestUnseenUserHasZeroStats(t *testing.T) {
	m := NewManager()
	s := m.GetUserStats("unknown")
	if s.Wins != 0 || s.Losses != 0 || s.Draws != 0 {
		t.Fatalf("expected zeroed stats for unseen user, got %+v", s)
	}
}

func TestUserWinsIncremented(t *testing.T) {
	m := NewManager()
	g := game.NewGame("g1", 3, 3, "alice", "bob")
	// simulate a finished game where Alice wins
	g.State = game.StateFinished
	g.Winner = game.PlayerX
	m.updateStatsOnGameEnd(g)

	s := m.GetUserStats("alice")
	if s.Wins != 1 {
		t.Fatalf("expected alice wins=1, got %d", s.Wins)
	}
	if s.Losses != 0 || s.Draws != 0 {
		t.Fatalf("unexpected alice stats: %+v", s)
	}

	sBob := m.GetUserStats("bob")
	if sBob.Losses != 1 {
		t.Fatalf("expected bob losses=1, got %d", sBob.Losses)
	}
}

func TestUserLosesIncremented(t *testing.T) {
	m := NewManager()
	g := game.NewGame("g2", 3, 3, "carol", "dave")
	g.State = game.StateFinished
	g.Winner = game.PlayerO
	m.updateStatsOnGameEnd(g)

	s := m.GetUserStats("dave")
	if s.Wins != 1 {
		t.Fatalf("expected dave wins=1, got %d", s.Wins)
	}

	sCarol := m.GetUserStats("carol")
	if sCarol.Losses != 1 {
		t.Fatalf("expected carol losses=1, got %d", sCarol.Losses)
	}
}

func TestDrawIncrementsBoth(t *testing.T) {
	m := NewManager()
	g := game.NewGame("g3", 3, 3, "eve", "frank")
	g.State = game.StateFinished
	g.Winner = game.PlayerNone
	m.updateStatsOnGameEnd(g)

	sE := m.GetUserStats("eve")
	sF := m.GetUserStats("frank")
	if sE.Draws != 1 || sF.Draws != 1 {
		t.Fatalf("expected draws incremented for both, got eve=%+v frank=%+v", sE, sF)
	}
}
