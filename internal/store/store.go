package store

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/game"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/obs"
)

var (
	ErrGameExists     = errors.New("game already exists")
	ErrGameNotFound   = errors.New("game not found")
	ErrNotPlayersTurn = errors.New("not player's turn")
	ErrGameNotActive  = errors.New("game is not active")
	ErrInvalidPlayer  = errors.New("invalid player for game")
)

// UserStats holds per-user aggregated statistics.
type UserStats struct {
	Wins   int
	Losses int
	Draws  int
}

// GameManager manages active games and enforces turn ordering.
type GameManager struct {
	mu          sync.RWMutex
	games       map[string]*game.Game
	locks       map[string]*sync.Mutex
	idempotency map[string]*game.Game // key: gameID|userID|token -> snapshot

	// stats
	stats   map[string]*UserStats
	statsMu sync.RWMutex
}

// NewManager constructs a GameManager.
func NewManager() *GameManager {
	return &GameManager{
		games:       make(map[string]*game.Game),
		locks:       make(map[string]*sync.Mutex),
		idempotency: make(map[string]*game.Game),
		stats:       make(map[string]*UserStats),
	}
}

// CreateGame stores a new game.
func (m *GameManager) CreateGame(g *game.Game) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.games[g.ID]; ok {
		return ErrGameExists
	}
	m.games[g.ID] = deepCopyGame(g)
	m.locks[g.ID] = &sync.Mutex{}
	// observability: game created
	obs.LogGameCreated(g.ID, g.PlayerXID)
	return nil
}

// GetGame returns a deep copy of the game state.
func (m *GameManager) GetGame(gameID string) (*game.Game, error) {
	m.mu.RLock()
	g, ok := m.games[gameID]
	if !ok {
		m.mu.RUnlock()
		return nil, ErrGameNotFound
	}
	// lock per-game to get consistent snapshot
	plock := m.locks[gameID]
	m.mu.RUnlock()

	plock.Lock()
	defer plock.Unlock()
	return deepCopyGame(g), nil
}

func keyForIdemp(gameID, userID, token string) string {
	return fmt.Sprintf("%s|%s|%s", gameID, userID, token)
}

// MakeMove applies a move with idempotency handling.
func (m *GameManager) MakeMove(gameID string, userID string, x, y int, clientToken string) (*game.Game, error) {
	m.mu.Lock()
	g, ok := m.games[gameID]
	if !ok {
		m.mu.Unlock()
		return nil, ErrGameNotFound
	}
	// ensure per-game lock exists
	plock, ok := m.locks[gameID]
	if !ok {
		plock = &sync.Mutex{}
		m.locks[gameID] = plock
	}
	// check idempotency
	idKey := keyForIdemp(gameID, userID, clientToken)
	if clientToken != "" {
		if res, ok := m.idempotency[idKey]; ok {
			m.mu.Unlock()
			return deepCopyGame(res), nil
		}
	}
	// lock per-game while holding manager lock to avoid race creating plock
	plock.Lock()
	m.mu.Unlock()
	defer plock.Unlock()

	// validate state
	if g.State != game.StateActive {
		return nil, ErrGameNotActive
	}
	// determine player's symbol
	var p game.Player
	if userID == g.PlayerXID {
		p = game.PlayerX
	} else if userID == g.PlayerOID {
		p = game.PlayerO
	} else {
		return nil, ErrInvalidPlayer
	}
	// call domain MakeMove
	start := time.Now()
	err := g.MakeMove(userID, x, y, p)
	dur := time.Since(start)
	if err != nil {
		return nil, err
	}
	// observability: record move
	obs.LogMove(g.ID, userID, x, y, "ok", dur)
	// if game finished, update stats and emit finished metric/log
	if g.State == game.StateFinished {
		m.updateStatsOnGameEnd(g)
		// outcome mapping
		out := "draw"
		switch g.Winner {
		case game.PlayerX:
			out = "X"
		case game.PlayerO:
			out = "O"
		case game.PlayerNone:
			out = "draw"
		}
		obs.LogGameFinished(g.ID, out)
	}
	// store idempotency result if token provided
	if clientToken != "" {
		m.mu.Lock()
		m.idempotency[idKey] = deepCopyGame(g)
		m.mu.Unlock()
	}
	return deepCopyGame(g), nil
}

// Resign marks the opponent as the winner and finishes the game.
func (m *GameManager) Resign(gameID, userID string) (*game.Game, error) {
	m.mu.Lock()
	g, ok := m.games[gameID]
	if !ok {
		m.mu.Unlock()
		return nil, ErrGameNotFound
	}
	plock, ok := m.locks[gameID]
	if !ok {
		plock = &sync.Mutex{}
		m.locks[gameID] = plock
	}
	plock.Lock()
	m.mu.Unlock()
	defer plock.Unlock()

	if g.State != game.StateActive && g.State != game.StatePending {
		return nil, ErrGameNotActive
	}
	var winner game.Player
	if userID == g.PlayerXID {
		winner = game.PlayerO
	} else if userID == g.PlayerOID {
		winner = game.PlayerX
	} else {
		return nil, ErrInvalidPlayer
	}
	g.Winner = winner
	g.State = game.StateFinished
	m.updateStatsOnGameEnd(g)
	// observability: finished
	out := "draw"
	switch g.Winner {
	case game.PlayerX:
		out = "X"
	case game.PlayerO:
		out = "O"
	case game.PlayerNone:
		out = "draw"
	}
	obs.LogGameFinished(g.ID, out)
	return deepCopyGame(g), nil
}

// GetUserStats returns a copy of the user's stats; zeroed if none exist.
func (m *GameManager) GetUserStats(userID string) *UserStats {
	m.statsMu.RLock()
	defer m.statsMu.RUnlock()
	if s, ok := m.stats[userID]; ok {
		// return a copy
		return &UserStats{Wins: s.Wins, Losses: s.Losses, Draws: s.Draws}
	}
	return &UserStats{}
}

// updateStatsOnGameEnd updates per-user stats when a game finishes.
func (m *GameManager) updateStatsOnGameEnd(g *game.Game) {
	// Acquire stats lock for update
	m.statsMu.Lock()
	defer m.statsMu.Unlock()
	px := g.PlayerXID
	po := g.PlayerOID
	// ensure entries exist
	if _, ok := m.stats[px]; !ok {
		m.stats[px] = &UserStats{}
	}
	if po != "" {
		if _, ok := m.stats[po]; !ok {
			m.stats[po] = &UserStats{}
		}
	}
	// Winner handling
	switch g.Winner {
	case game.PlayerX:
		m.stats[px].Wins++
		if po != "" {
			m.stats[po].Losses++
		}
	case game.PlayerO:
		m.stats[po].Wins++
		m.stats[px].Losses++
	case game.PlayerNone:
		// draw
		m.stats[px].Draws++
		if po != "" {
			m.stats[po].Draws++
		}
	}
}

// deepCopyGame makes a deep copy of a Game struct.
func deepCopyGame(src *game.Game) *game.Game {
	if src == nil {
		return nil
	}
	b := make([][]game.Player, src.BoardSize)
	for i := 0; i < src.BoardSize; i++ {
		b[i] = make([]game.Player, src.BoardSize)
		copy(b[i], src.Board[i])
	}
	copy := &game.Game{
		ID:          src.ID,
		Board:       b,
		BoardSize:   src.BoardSize,
		WinLength:   src.WinLength,
		CurrentTurn: src.CurrentTurn,
		Winner:      src.Winner,
		State:       src.State,
		MoveCount:   src.MoveCount,
		PlayerXID:   src.PlayerXID,
		PlayerOID:   src.PlayerOID,
	}
	return copy
}

// UpsertGame stores or replaces a game regardless of previous existence.
func (m *GameManager) UpsertGame(g *game.Game) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.games[g.ID] = deepCopyGame(g)
	if _, ok := m.locks[g.ID]; !ok {
		m.locks[g.ID] = &sync.Mutex{}
	}
	// observability: if game is pending or active, increment appropriate gauges
	if g.State == game.StatePending {
		obs.IncPendingGames()
	} else if g.State == game.StateActive {
		obs.IncActiveGames()
	}
}
