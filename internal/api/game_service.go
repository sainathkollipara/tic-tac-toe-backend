package api

import (
	"context"
	"sync"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/game"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/store"
	pb "github.com/sainathkollipara/tic-tac-toe-backend/pkg/pb/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GameService implements GameServiceServer
type GameService struct {
	pb.UnimplementedGameServiceServer
	mgr *store.GameManager
	// watchers per gameID
	watchersMu sync.Mutex
	watchers   map[string]map[string]chan *pb.GameEvent // gameID -> userID -> chan
}

func NewGameService(mgr *store.GameManager) *GameService {
	return &GameService{
		mgr:      mgr,
		watchers: make(map[string]map[string]chan *pb.GameEvent),
	}
}

func (s *GameService) WatchGame(req *pb.WatchGameRequest, stream pb.GameService_WatchGameServer) error {
	userID := req.UserId
	gameID := req.GameId
	// create and register watcher
	evtCh := make(chan *pb.GameEvent, 8)

	s.watchersMu.Lock()
	if _, ok := s.watchers[gameID]; !ok {
		s.watchers[gameID] = make(map[string]chan *pb.GameEvent)
	}
	// set watcher
	s.watchers[gameID][userID] = evtCh
	s.watchersMu.Unlock()
	defer func() {
		// remove watcher without closing channel to avoid races with notifier
		s.watchersMu.Lock()
		if m, ok := s.watchers[gameID]; ok {
			delete(m, userID)
			if len(m) == 0 {
				delete(s.watchers, gameID)
			}
		}
		s.watchersMu.Unlock()
	}()

	// send initial snapshot
	g, err := s.mgr.GetGame(gameID)
	if err == nil {
		if err := stream.Send(GameToEvent(g)); err != nil {
			return err
		}
	}

	// listen for events and context cancellation
	ctx := stream.Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-evtCh:
			if !ok {
				return nil
			}
			if err := stream.Send(ev); err != nil {
				return err
			}
		}
	}
}

func (s *GameService) notifyWatchers(g *game.Game) {
	s.watchersMu.Lock()
	defer s.watchersMu.Unlock()
	if g == nil {
		return
	}
	events, ok := s.watchers[g.ID]
	if !ok {
		return
	}
	ev := GameToEvent(g)
	for _, ch := range events {
		// non-blocking send; don't close channels elsewhere
		select {
		case ch <- ev:
		default:
		}
	}
}

func mapErrToStatus(err error) error {
	if err == nil {
		return nil
	}
	// domain errors from store or game packages
	switch err {
	case store.ErrGameNotFound:
		return status.Error(codes.NotFound, err.Error())
	case store.ErrGameNotActive, store.ErrNotPlayersTurn, game.ErrNotActive:
		return status.Error(codes.FailedPrecondition, err.Error())
	case store.ErrInvalidPlayer:
		return status.Error(codes.InvalidArgument, err.Error())
	case game.ErrNotPlayersTurn:
		return status.Error(codes.FailedPrecondition, err.Error())
	case game.ErrCellOccupied, game.ErrOutOfBounds:
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func (s *GameService) MakeMove(ctx context.Context, req *pb.MakeMoveRequest) (*pb.MoveResult, error) {
	g, err := s.mgr.MakeMove(req.GameId, req.UserId, int(req.X), int(req.Y), req.IdempotencyToken)
	if err != nil {
		return nil, mapErrToStatus(err)
	}
	// notify watchers
	s.notifyWatchers(g)
	return &pb.MoveResult{Success: true, GameState: GameToState(g)}, nil
}

func (s *GameService) GetGame(ctx context.Context, req *pb.GetGameRequest) (*pb.GameState, error) {
	g, err := s.mgr.GetGame(req.GameId)
	if err != nil {
		return nil, mapErrToStatus(err)
	}
	return GameToState(g), nil
}

func (s *GameService) ResignGame(ctx context.Context, req *pb.ResignGameRequest) (*pb.GameState, error) {
	g, err := s.mgr.Resign(req.GameId, req.UserId)
	if err != nil {
		return nil, mapErrToStatus(err)
	}
	// notify watchers
	s.notifyWatchers(g)
	return GameToState(g), nil
}
