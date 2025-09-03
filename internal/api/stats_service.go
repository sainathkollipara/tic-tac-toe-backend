package api

import (
	"context"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/store"
	pb "github.com/sainathkollipara/tic-tac-toe-backend/pkg/pb/api"
)

type StatsService struct {
	pb.UnimplementedStatsServiceServer
	mgr *store.GameManager
}

func NewStatsService(mgr *store.GameManager) *StatsService {
	return &StatsService{mgr: mgr}
}

func (s *StatsService) GetUserStats(ctx context.Context, req *pb.GetUserStatsRequest) (*pb.UserStats, error) {
	us := s.mgr.GetUserStats(req.UserId)
	return &pb.UserStats{Wins: int32(us.Wins), Losses: int32(us.Losses), Draws: int32(us.Draws)}, nil
}
