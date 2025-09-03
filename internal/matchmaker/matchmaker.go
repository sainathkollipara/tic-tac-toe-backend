package matchmaker

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/game"
)

// Variant describes a game variant (board size and win length).
type Variant struct {
	BoardSize int
	WinLength int
}

func (v Variant) String() string {
	return fmt.Sprintf("%dx%d", v.BoardSize, v.WinLength)
}

var (
	ErrGameNotFound    = errors.New("game not found")
	ErrGameFull        = errors.New("game already full")
	ErrAlreadyJoined   = errors.New("user already joined")
	ErrNoOpponentFound = errors.New("no opponent found")
)

// Matchmaker handles simple in-memory matchmaking.
type Matchmaker struct {
	mu           sync.Mutex
	pending      map[string][]string    // variant -> queue of waiting userIDs
	pendingByUser map[string]string     // userID -> pending gameID
	games        map[string]*game.Game  // gameID -> Game
}

// New creates a new Matchmaker.
func New() *Matchmaker {
	return &Matchmaker{
		pending:      make(map[string][]string),
		pendingByUser: make(map[string]string),
		games:        make(map[string]*game.Game),
	}
}

// StartOrJoin attempts to match the user into an existing pending player or queues them.
func (m *Matchmaker) StartOrJoin(userID string, v Variant) (*game.Game, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := v.String()
	// If someone is waiting, pair them
	queue := m.pending[key]
	if len(queue) > 0 {
		opponent := queue[0]
		m.pending[key] = queue[1:]
		// remove pendingByUser for opponent
		delete(m.pendingByUser, opponent)

		// create game id
		gameID := fmt.Sprintf("game-%d", time.Now().UnixNano())
		// randomly assign X/O
		var px, po string
		if time.Now().UnixNano()%2 == 0 {
			px = userID
			po = opponent
		} else {
			px = opponent
			po = userID
		}
		g := game.NewGame(gameID, v.BoardSize, v.WinLength, px, po)
		m.games[gameID] = g
		return g, nil
	}

	// Otherwise queue the user and create a pending placeholder game
	m.pending[key] = append(m.pending[key], userID)
	gameID := fmt.Sprintf("pending-%s-%d", userID, time.Now().UnixNano())
	g := game.NewGame(gameID, v.BoardSize, v.WinLength, userID, "")
	g.State = game.StatePending
	m.games[gameID] = g
	m.pendingByUser[userID] = gameID
	return g, nil
}

// JoinGame allows a user to join an existing pending game by ID.
func (m *Matchmaker) JoinGame(userID, gameID string) (*game.Game, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g, ok := m.games[gameID]
	if !ok {
		return nil, ErrGameNotFound
	}
	if g.State != game.StatePending {
		return nil, ErrGameFull
	}
	// ensure not joining twice
	if g.PlayerXID == userID || g.PlayerOID == userID {
		return nil, ErrAlreadyJoined
	}
	// assign second player into the open slot (PlayerOID)
	if g.PlayerXID == "" {
		g.PlayerXID = userID
	} else if g.PlayerOID == "" {
		g.PlayerOID = userID
	} else {
		return nil, ErrGameFull
	}
	g.State = game.StateActive
	m.games[gameID] = g
	// remove from pending queue if present
	vkey := fmt.Sprintf("%dx%d", g.BoardSize, g.WinLength)
	// remove userID from pending[vkey] if exists
	queue := m.pending[vkey]
	newq := make([]string, 0, len(queue))
	for _, uid := range queue {
		if uid == g.PlayerXID {
			continue
		}
		newq = append(newq, uid)
	}
	m.pending[vkey] = newq
	// clear pendingByUser for playerX
	delete(m.pendingByUser, g.PlayerXID)
	return g, nil
}

// ListPending returns all pending games for a variant.
func (m *Matchmaker) ListPending(v Variant) []*game.Game {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := v.String()
	users := m.pending[key]
	out := make([]*game.Game, 0, len(users))
	for _, u := range users {
		if gid, ok := m.pendingByUser[u]; ok {
			if g, ok2 := m.games[gid]; ok2 {
				out = append(out, g)
			}
		}
	}
	return out
}
