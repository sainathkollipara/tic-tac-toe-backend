package game

import "testing"

func TestHorizontalWin(t *testing.T) {
	t.Run("3x3 horizontal", func(t *testing.T) {
		g := NewGame("h1", 3, 3, "u1", "u2")
		_ = g.MakeMove("u1", 0, 0, PlayerX)
		_ = g.MakeMove("u2", 0, 1, PlayerO)
		_ = g.MakeMove("u1", 1, 0, PlayerX)
		_ = g.MakeMove("u2", 1, 1, PlayerO)
		err := g.MakeMove("u1", 2, 0, PlayerX)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if g.Winner != PlayerX {
			t.Fatalf("expected winner X, got %v", g.Winner)
		}
	})
}

func TestVerticalWin(t *testing.T) {
	t.Run("3x3 vertical", func(t *testing.T) {
		g := NewGame("v1", 3, 3, "u1", "u2")
		_ = g.MakeMove("u1", 0, 0, PlayerX)
		_ = g.MakeMove("u2", 1, 0, PlayerO)
		_ = g.MakeMove("u1", 0, 1, PlayerX)
		_ = g.MakeMove("u2", 1, 1, PlayerO)
		err := g.MakeMove("u1", 0, 2, PlayerX)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if g.Winner != PlayerX {
			t.Fatalf("expected winner X, got %v", g.Winner)
		}
	})
}

func TestDiagonalWin(t *testing.T) {
	t.Run("3x3 diagonal", func(t *testing.T) {
		g := NewGame("d1", 3, 3, "u1", "u2")
		_ = g.MakeMove("u1", 0, 0, PlayerX)
		_ = g.MakeMove("u2", 1, 0, PlayerO)
		_ = g.MakeMove("u1", 1, 1, PlayerX)
		_ = g.MakeMove("u2", 2, 0, PlayerO)
		err := g.MakeMove("u1", 2, 2, PlayerX)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if g.Winner != PlayerX {
			t.Fatalf("expected winner X, got %v", g.Winner)
		}
	})
}

func TestNoWinOngoing(t *testing.T) {
	t.Run("ongoing game", func(t *testing.T) {
		g := NewGame("o1", 3, 3, "u1", "u2")
		_ = g.MakeMove("u1", 0, 0, PlayerX)
		_ = g.MakeMove("u2", 1, 0, PlayerO)
		_ = g.MakeMove("u1", 2, 0, PlayerX)
		if g.Winner != PlayerNone {
			t.Fatalf("expected no winner yet, got %v", g.Winner)
		}
		if g.State != StateActive {
			t.Fatalf("expected state active, got %v", g.State)
		}
	})
}

func TestDrawDetection(t *testing.T) {
	t.Run("draw 3x3", func(t *testing.T) {
		g := NewGame("draw1", 3, 3, "u1", "u2")
		moves := []struct {
			x int
			y int
			p Player
		}{
			{0, 0, PlayerX},
			{1, 0, PlayerO},
			{2, 0, PlayerX},
			{1, 1, PlayerO},
			{0, 1, PlayerX},
			{2, 1, PlayerO},
			{1, 2, PlayerX},
			{0, 2, PlayerO},
			{2, 2, PlayerX},
		}
		for _, m := range moves {
			user := "u1"
			if m.p == PlayerO {
				user = "u2"
			}
			_ = g.MakeMove(user, m.x, m.y, m.p)
		}
		if !g.IsDraw() {
			t.Fatalf("expected draw, got winner %v state %v", g.Winner, g.State)
		}
	})

	t.Run("4x4 winLength=3", func(t *testing.T) {
		g := NewGame("v4", 4, 3, "u1", "u2")
		_ = g.MakeMove("u1", 0, 0, PlayerX)
		_ = g.MakeMove("u2", 0, 1, PlayerO)
		_ = g.MakeMove("u1", 1, 0, PlayerX)
		_ = g.MakeMove("u2", 1, 1, PlayerO)
		err := g.MakeMove("u1", 2, 0, PlayerX)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if g.Winner != PlayerX {
			t.Fatalf("expected winner X on 4x4 with winLength=3, got %v", g.Winner)
		}
	})
}
