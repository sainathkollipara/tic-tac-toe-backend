package api

import (
	"context"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/matchmaker"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/store"
	pb "github.com/sainathkollipara/tic-tac-toe-backend/pkg/pb/api"
)

type MatchmakingService struct {
	pb.UnimplementedMatchmakingServiceServer
	mm  *matchmaker.Matchmaker
	mgr *store.GameManager
}

func NewMatchmakingService(mm *matchmaker.Matchmaker, mgr *store.GameManager) *MatchmakingService {
	return &MatchmakingService{mm: mm, mgr: mgr}
}

func (s *MatchmakingService) StartOrJoinGame(ctx context.Context, req *pb.StartOrJoinRequest) (*pb.GameSummary, error) {
	v := matchmaker.Variant{BoardSize: int(req.BoardSize), WinLength: int(req.WinLength)}
	g, err := s.mm.StartOrJoin(req.UserId, v)
	if err != nil {
		return nil, err
	}
	// ensure game exists in store manager (ignore if already present)
	s.mgr.UpsertGame(g)
	return GameToSummary(g), nil
}

func (s *MatchmakingService) ListPendingGames(req *pb.ListPendingRequest, stream pb.MatchmakingService_ListPendingGamesServer) error {
	v := matchmaker.Variant{BoardSize: int(req.BoardSize), WinLength: int(req.WinLength)}
	pending := s.mm.ListPending(v)
	for _, g := range pending {
		if err := stream.Send(GameToSummary(g)); err != nil {
			return err
		}
	}
	return nil
}

func (s *MatchmakingService) JoinGame(ctx context.Context, req *pb.JoinGameRequest) (*pb.GameSummary, error) {
	g, err := s.mm.JoinGame(req.UserId, req.GameId)
	if err != nil {
		return nil, err
	}
	s.mgr.UpsertGame(g)
	return GameToSummary(g), nil
}
