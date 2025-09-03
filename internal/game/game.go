package game

import (
	"errors"
	"fmt"
)

// Player represents a cell owner.
type Player int

const (
	PlayerNone Player = 0
	PlayerX    Player = 1
	PlayerO    Player = 2
)

func (p Player) String() string {
	switch p {
	case PlayerX:
		return "X"
	case PlayerO:
		return "O"
	default:
		return "-"
	}
}

// GameState represents lifecycle of a game.
type GameState int

const (
	StatePending GameState = iota
	StateActive
	StateFinished
)

// Game is the domain model for a tic-tac-toe game.
type Game struct {
	ID          string
	Board       [][]Player
	BoardSize   int
	WinLength   int
	CurrentTurn Player
	Winner      Player
	State       GameState
	MoveCount   int
	PlayerXID   string
	PlayerOID   string
}

// NewGame creates a new game with given id, size, win length, and optional player ids.
func NewGame(id string, size int, winLength int, playerXID, playerOID string) *Game {
	if size < 1 {
		size = 3
	}
	if winLength <= 0 || winLength > size {
		winLength = size
	}
	b := make([][]Player, size)
	for i := 0; i < size; i++ {
		b[i] = make([]Player, size)
		for j := 0; j < size; j++ {
			b[i][j] = PlayerNone
		}
	}
	return &Game{
		ID:          id,
		Board:       b,
		BoardSize:   size,
		WinLength:   winLength,
		CurrentTurn: PlayerX,
		Winner:      PlayerNone,
		State:       StateActive,
		MoveCount:   0,
		PlayerXID:   playerXID,
		PlayerOID:   playerOID,
	}
}

var (
	ErrNotActive      = errors.New("game is not active")
	ErrNotPlayersTurn = errors.New("not player's turn")
	ErrCellOccupied   = errors.New("cell already occupied")
	ErrOutOfBounds    = errors.New("coordinates out of bounds")
)

// MakeMove attempts to apply a move for player p at (x,y).
func (g *Game) MakeMove(userID string, x, y int, p Player) error {
	if g.State != StateActive {
		return ErrNotActive
	}
	// validate turn by player symbol
	if p != g.CurrentTurn {
		return ErrNotPlayersTurn
	}
	// validate turn by user id when available
	expected := g.currentUserID()
	if expected != "" && userID != expected {
		return ErrNotPlayersTurn
	}
	if x < 0 || y < 0 || x >= g.BoardSize || y >= g.BoardSize {
		return ErrOutOfBounds
	}
	if g.Board[y][x] != PlayerNone {
		return ErrCellOccupied
	}
	g.Board[y][x] = p
	g.MoveCount++
	// Check winner
	if g.checkWinner(x, y, p) {
		g.Winner = p
		g.State = StateFinished
		return nil
	}
	// Check draw
	if g.IsDraw() {
		g.Winner = PlayerNone
		g.State = StateFinished
		return nil
	}
	// Switch turn
	if p == PlayerX {
		g.CurrentTurn = PlayerO
	} else {
		g.CurrentTurn = PlayerX
	}
	return nil
}

// currentUserID returns the expected user id for the current turn, or empty if not set.
func (g *Game) currentUserID() string {
	if g.CurrentTurn == PlayerX {
		return g.PlayerXID
	}
	return g.PlayerOID
}

// IsDraw returns true when board is full and there is no winner.
func (g *Game) IsDraw() bool {
	return g.MoveCount >= g.BoardSize*g.BoardSize && g.Winner == PlayerNone
}

// checkWinner inspects row, column and both diagonals for a win at (x,y).
func (g *Game) checkWinner(x, y int, p Player) bool {
	// directions: horizontal, vertical, diag1 (\), diag2 (/)
	dirs := [][2]int{{1, 0}, {0, 1}, {1, 1}, {1, -1}}
	for _, d := range dirs {
		dx, dy := d[0], d[1]
		count := 1 + g.countDirection(x, y, dx, dy, p) + g.countDirection(x, y, -dx, -dy, p)
		if count >= g.WinLength {
			return true
		}
	}
	return false
}

func (g *Game) countDirection(x, y, dx, dy int, p Player) int {
	count := 0
	cx, cy := x+dx, y+dy
	for cx >= 0 && cy >= 0 && cx < g.BoardSize && cy < g.BoardSize {
		if g.Board[cy][cx] != p {
			break
		}
		count++
		cx += dx
		cy += dy
	}
	return count
}

// String renders the board for debugging.
func (g *Game) String() string {
	s := fmt.Sprintf("Game %s (size=%d win=%d)\n", g.ID, g.BoardSize, g.WinLength)
	for y := 0; y < g.BoardSize; y++ {
		for x := 0; x < g.BoardSize; x++ {
			s += g.Board[y][x].String()
		}
		s += "\n"
	}
	return s
}
