package store

import (
	"testing"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/game"
)

func TestMakeMoveSequence(t *testing.T) {
	m := NewManager()
	g := game.NewGame("s1", 3, 3, "u1", "u2")
	_ = m.CreateGame(g)
	_, err := m.MakeMove(g.ID, "u1", 0, 0, "t1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// out of turn
	_, err = m.MakeMove(g.ID, "u1", 1, 0, "t2")
	if err == nil {
		t.Fatalf("expected error for out of turn")
	}
}

func TestDuplicateMoveIdempotency(t *testing.T) {
	m := NewManager()
	g := game.NewGame("s2", 3, 3, "u1", "u2")
	_ = m.CreateGame(g)
	res1, err := m.MakeMove(g.ID, "u1", 0, 0, "tok")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	res2, err := m.MakeMove(g.ID, "u1", 0, 0, "tok")
	if err != nil {
		t.Fatalf("unexpected error on idemp: %v", err)
	}
	if res1.MoveCount != res2.MoveCount {
		t.Fatalf("expected idempotent result same MoveCount")
	}
}

func TestWinTransition(t *testing.T) {
	m := NewManager()
	g := game.NewGame("s3", 3, 3, "u1", "u2")
	_ = m.CreateGame(g)
	_, _ = m.MakeMove(g.ID, "u1", 0, 0, "t1")
	_, _ = m.MakeMove(g.ID, "u2", 1, 0, "t2")
	_, _ = m.MakeMove(g.ID, "u1", 1, 1, "t3")
	_, err := m.MakeMove(g.ID, "u2", 2, 0, "t4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// X should win next
	_, err = m.MakeMove(g.ID, "u1", 2, 2, "t5")
	if err != nil {
		t.Fatalf("unexpected error final move: %v", err)
	}
	sg, _ := m.GetGame(g.ID)
	if sg.State != game.StateFinished {
		t.Fatalf("expected finished after win")
	}
}

func TestResignMarksOpponent(t *testing.T) {
	m := NewManager()
	g := game.NewGame("s4", 3, 3, "u1", "u2")
	_ = m.CreateGame(g)
	_, err := m.Resign(g.ID, "u1")
	if err != nil {
		t.Fatalf("unexpected error on resign: %v", err)
	}
	sg, _ := m.GetGame(g.ID)
	if sg.State != game.StateFinished || sg.Winner == game.PlayerNone {
		t.Fatalf("expected finished with winner")
	}
}
