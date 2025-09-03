package tests

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/api"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/matchmaker"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/store"
	pb "github.com/sainathkollipara/tic-tac-toe-backend/pkg/pb/api"
	"google.golang.org/grpc"
)

func startTestServer(t *testing.T) (addr string, cleanup func()) {
	mm := matchmaker.New()
	mgr := store.NewManager()
	grpcSrv := grpc.NewServer()
	// register generated service descriptors with our implementations
	pb.RegisterMatchmakingServiceServer(grpcSrv, api.NewMatchmakingService(mm, mgr))
	pb.RegisterGameServiceServer(grpcSrv, api.NewGameService(mgr))
	pb.RegisterStatsServiceServer(grpcSrv, api.NewStatsService(mgr))

	lis, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("listen failed: %v", err)
	}
	go grpcSrv.Serve(lis)
	return lis.Addr().String(), func() { grpcSrv.Stop(); lis.Close() }
}

func TestEndToEndMatchAndPlay(t *testing.T) {
	addr, cleanup := startTestServer(t)
	defer cleanup()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, addr, grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn.Close()

	mmc := pb.NewMatchmakingServiceClient(conn)
	gc := pb.NewGameServiceClient(conn)
	sc := pb.NewStatsServiceClient(conn)

	// two players start or join
	g1, err := mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "p1", BoardSize: 3, WinLength: 3})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	g2, err := mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "p2", BoardSize: 3, WinLength: 3})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if g1.GameId == g2.GameId {
		t.Logf("matched on same game id: %s", g1.GameId)
	}

	// simulate a few moves via MakeMove
	_, _ = gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: "p1", GameId: g1.GameId, X: 0, Y: 0, IdempotencyToken: "t1"})
	_, _ = gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: "p2", GameId: g1.GameId, X: 1, Y: 0, IdempotencyToken: "t2"})
	_, _ = gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: "p1", GameId: g1.GameId, X: 0, Y: 1, IdempotencyToken: "t3"})
	_, _ = gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: "p2", GameId: g1.GameId, X: 1, Y: 1, IdempotencyToken: "t4"})
	_, _ = gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: "p1", GameId: g1.GameId, X: 0, Y: 2, IdempotencyToken: "t5"})

	// stats updated
	us, err := sc.GetUserStats(ctx, &pb.GetUserStatsRequest{UserId: "p1"})
	if err != nil {
		t.Fatalf("stats failed: %v", err)
	}
	if us.Wins != 1 {
		t.Fatalf("expected p1 wins=1 got %d", us.Wins)
	}
}
