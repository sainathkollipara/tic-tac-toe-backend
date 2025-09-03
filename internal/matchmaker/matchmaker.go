package matchmaker

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/game"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/obs"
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
	mu            sync.Mutex
	pending       map[string][]string   // variant -> queue of waiting userIDs
	pendingByUser map[string]string     // userID -> pending gameID
	games         map[string]*game.Game // gameID -> Game
}

// New creates a new Matchmaker.
func New() *Matchmaker {
	return &Matchmaker{
		pending:       make(map[string][]string),
		pendingByUser: make(map[string]string),
		games:         make(map[string]*game.Game),
	}
}

// helper to remove a set of ids from a queue slice, preserving order.
func removeIDsFromQueue(queue []string, remove map[string]bool) []string {
	if len(remove) == 0 || len(queue) == 0 {
		return queue
	}
	out := make([]string, 0, len(queue))
	for _, v := range queue {
		if remove[v] {
			continue
		}
		out = append(out, v)
	}
	return out
}

// StartOrJoin attempts to match the user into an existing pending player or queues them.
func (m *Matchmaker) StartOrJoin(userID string, v Variant) (*game.Game, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := v.String()
	// If user already queued, return existing placeholder (idempotent)
	if gid, ok := m.pendingByUser[userID]; ok {
		if g, ok2 := m.games[gid]; ok2 {
			return g, nil
		}
	}

	queue := m.pending[key]
	if len(queue) > 0 {
		// pop opponent from front
		opponent := queue[0]
		m.pending[key] = queue[1:]
		// find opponent's pending game id (if any)
		if oppGid, ok := m.pendingByUser[opponent]; ok {
			if pg, ok2 := m.games[oppGid]; ok2 {
				// reuse placeholder game and fill second slot
				// assign X/O randomly while preserving placeholder owner
				if time.Now().UnixNano()%2 == 0 {
					// keep placeholder X as-is, set opponent as O
					if pg.PlayerOID == "" {
						pg.PlayerOID = userID
					} else {
						// fallback: set X if O is occupied
						pg.PlayerXID = userID
					}
				} else {
					// swap roles: new user becomes X
					if pg.PlayerXID != "" {
						pg.PlayerOID = pg.PlayerXID
					}
					pg.PlayerXID = userID
				}
				pg.State = game.StateActive
				// cleanup pendingByUser for opponent and new user
				delete(m.pendingByUser, opponent)
				delete(m.pendingByUser, userID)
				m.games[oppGid] = pg
				// observability: log that the joining player has joined
				obs.LogPlayerJoined(pg.ID, userID)
				return pg, nil
			}
		}
		// if we couldn't find placeholder, fallthrough to create new game pairing
		// create new game id
		gameID := fmt.Sprintf("game-%d", time.Now().UnixNano())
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
		// ensure pendingByUser cleaned for opponent
		delete(m.pendingByUser, opponent)
		// observability: log game created and player joined
		obs.LogGameCreated(gameID, px)
		if po != "" {
			obs.LogPlayerJoined(gameID, po)
		}
		return g, nil
	}

	// Otherwise queue the user and create a pending placeholder game
	m.pending[key] = append(m.pending[key], userID)
	gameID := fmt.Sprintf("pending-%s-%d", userID, time.Now().UnixNano())
	g := game.NewGame(gameID, v.BoardSize, v.WinLength, userID, "")
	g.State = game.StatePending
	m.games[gameID] = g
	m.pendingByUser[userID] = gameID
	// observability: log pending game creation
	obs.LogGameCreated(gameID, userID)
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
	// assign second player into the open slot (prefer PlayerOID)
	if g.PlayerOID == "" {
		g.PlayerOID = userID
	} else if g.PlayerXID == "" {
		g.PlayerXID = userID
	} else {
		return nil, ErrGameFull
	}
	g.State = game.StateActive
	m.games[gameID] = g

	// cleanup pending queues and pendingByUser for both players
	vkey := fmt.Sprintf("%dx%d", g.BoardSize, g.WinLength)
	queue := m.pending[vkey]
	remove := map[string]bool{}
	if g.PlayerXID != "" {
		remove[g.PlayerXID] = true
	}
	if g.PlayerOID != "" {
		remove[g.PlayerOID] = true
	}
	m.pending[vkey] = removeIDsFromQueue(queue, remove)
	for id := range remove {
		delete(m.pendingByUser, id)
	}
	// observability: joining player
	obs.LogPlayerJoined(gameID, userID)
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
