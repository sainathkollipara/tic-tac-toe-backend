package matchmaker

import (
	"testing"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/game"
)

func TestStartOrJoinAutoMatch(t *testing.T) {
	m := New()
	v := Variant{BoardSize: 3, WinLength: 3}
	g1, _ := m.StartOrJoin("alice", v)
	g2, _ := m.StartOrJoin("bob", v)
	if g1.ID == g2.ID {
		// since second call should have matched and created a new game, g2 should be the created game
		if g2.State != game.StateActive {
			t.Fatalf("expected active game, got %v", g2.State)
		}
	} else {
		// When first call returns pending and second returns game, ensure both users are in games map
		if g1.State != game.StatePending || g2.State != game.StateActive {
			t.Fatalf("unexpected states: %v %v", g1.State, g2.State)
		}
	}
}

func TestStartOrJoinQueued(t *testing.T) {
	m := New()
	v := Variant{BoardSize: 3, WinLength: 3}
	g, _ := m.StartOrJoin("carol", v)
	if g.State != game.StatePending {
		t.Fatalf("expected pending, got %v", g.State)
	}
}

func TestJoinGameFillsPending(t *testing.T) {
	m := New()
	v := Variant{BoardSize: 3, WinLength: 3}
	g, _ := m.StartOrJoin("dave", v)
	// g is pending placeholder
	filled, err := m.JoinGame("erin", g.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filled.State != game.StateActive {
		t.Fatalf("expected active, got %v", filled.State)
	}
}

func TestDuplicateJoinRejected(t *testing.T) {
	m := New()
	v := Variant{BoardSize: 3, WinLength: 3}
	g, _ := m.StartOrJoin("frank", v)
	_, err := m.JoinGame("frank", g.ID)
	if err == nil {
		t.Fatalf("expected error on duplicate join")
	}
}

func TestMultipleVariantsIndependent(t *testing.T) {
	m := New()
	v1 := Variant{BoardSize: 3, WinLength: 3}
	v2 := Variant{BoardSize: 4, WinLength: 3}
	g1, _ := m.StartOrJoin("g1u1", v1)
	g2, _ := m.StartOrJoin("g2u1", v2)
	// Ensure both are pending in different queues
	if g1.State != game.StatePending || g2.State != game.StatePending {
		t.Fatalf("expected both pending")
	}
}
