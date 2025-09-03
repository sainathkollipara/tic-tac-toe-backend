package tests

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/api"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/matchmaker"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/store"
	pb "github.com/sainathkollipara/tic-tac-toe-backend/pkg/pb/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

func setupBufServer(t *testing.T) (*grpc.ClientConn, func()) {
	l := bufconn.Listen(bufSize)
	grpcSrv := grpc.NewServer()
	mm := matchmaker.New()
	mgr := store.NewManager()
	pb.RegisterMatchmakingServiceServer(grpcSrv, api.NewMatchmakingService(mm, mgr))
	pb.RegisterGameServiceServer(grpcSrv, api.NewGameService(mgr))
	pb.RegisterStatsServiceServer(grpcSrv, api.NewStatsService(mgr))

	go func() {
		_ = grpcSrv.Serve(l)
	}()
	dialer := func(context.Context, string) (net.Conn, error) { return l.Dial() }
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(dialer), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("failed to dial bufnet: %v", err)
	}
	cleanup := func() {
		conn.Close()
		grpcSrv.Stop()
		l.Close()
	}
	return conn, cleanup
}

// helper to receive final game state from a watch stream
func watchFinalState(t *testing.T, stream pb.GameService_WatchGameClient, out chan<- *pb.GameState, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		evt, err := stream.Recv()
		if err != nil {
			return
		}
		if evt == nil || evt.Snapshot == nil {
			continue
		}
		if evt.Snapshot.State == pb.GameStateEnum_FINISHED {
			select {
			case out <- evt.Snapshot:
			default:
			}
			return
		}
	}
}

func TestAcceptance_EndToEnd(t *testing.T) {
	conn, cleanup := setupBufServer(t)
	defer cleanup()

	mmc := pb.NewMatchmakingServiceClient(conn)
	gc := pb.NewGameServiceClient(conn)
	sc := pb.NewStatsServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	t.Run("happy-path", func(t *testing.T) {
		// start/join
		g1, err := mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "p1", BoardSize: 3, WinLength: 3})
		if err != nil {
			t.Fatalf("start failed: %v", err)
		}
		_, err = mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "p2", BoardSize: 3, WinLength: 3})
		if err != nil {
			t.Fatalf("start failed: %v", err)
		}
		gameID := g1.GameId
		if gameID == "" {
			t.Fatalf("empty game id")
		}

		// determine which user is X/O
		var p1IsX bool
		for _, p := range g1.Players {
			if p.UserId == "p1" && p.Player == pb.Player_PLAYER_X {
				p1IsX = true
			}
		}

		// start watch streams
		wctx1, cancel1 := context.WithCancel(ctx)
		defer cancel1()
		stream1, err := gc.WatchGame(wctx1, &pb.WatchGameRequest{UserId: "p1", GameId: gameID})
		if err != nil {
			t.Fatalf("watch1 failed: %v", err)
		}
		wctx2, cancel2 := context.WithCancel(ctx)
		defer cancel2()
		stream2, err := gc.WatchGame(wctx2, &pb.WatchGameRequest{UserId: "p2", GameId: gameID})
		if err != nil {
			t.Fatalf("watch2 failed: %v", err)
		}

		finalCh1 := make(chan *pb.GameState, 1)
		finalCh2 := make(chan *pb.GameState, 1)
		var wg sync.WaitGroup
		wg.Add(2)
		go watchFinalState(t, stream1, finalCh1, &wg)
		go watchFinalState(t, stream2, finalCh2, &wg)

		// helper to send move by user id
		sendMove := func(user string, x, y int, token string) *pb.MoveResult {
			res, err := gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: user, GameId: gameID, X: int32(x), Y: int32(y), IdempotencyToken: token})
			if err != nil {
				t.Fatalf("make move err: %v", err)
			}
			return res
		}

		// choose coordinates so p1 wins in column 0
		if p1IsX {
			sendMove("p1", 0, 0, "t1")
			sendMove("p2", 1, 0, "t2")
			sendMove("p1", 0, 1, "t3")
			sendMove("p2", 1, 1, "t4")
			sendMove("p1", 0, 2, "t5")
		} else {
			sendMove("p2", 0, 0, "t1")
			sendMove("p1", 1, 0, "t2")
			sendMove("p2", 0, 1, "t3")
			sendMove("p1", 1, 1, "t4")
			sendMove("p2", 0, 2, "t5")
		}

		// wait for final states
		select {
		case fs := <-finalCh1:
			if fs.Winner == pb.Winner_WINNER_UNSPECIFIED || fs.Winner == pb.Winner_WINNER_NONE {
				t.Fatalf("unexpected winner: %v", fs.Winner)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timeout waiting for final state stream1")
		}
		select {
		case fs := <-finalCh2:
			if fs.Winner == pb.Winner_WINNER_UNSPECIFIED || fs.Winner == pb.Winner_WINNER_NONE {
				t.Fatalf("unexpected winner: %v", fs.Winner)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timeout waiting for final state stream2")
		}
		wg.Wait()

		// stats updated
		us1, err := sc.GetUserStats(ctx, &pb.GetUserStatsRequest{UserId: "p1"})
		if err != nil {
			t.Fatalf("stats failed: %v", err)
		}
		us2, err := sc.GetUserStats(ctx, &pb.GetUserStatsRequest{UserId: "p2"})
		if err != nil {
			t.Fatalf("stats failed: %v", err)
		}
		if p1IsX {
			if us1.Wins != 1 {
				t.Fatalf("expected p1 wins=1 got %d", us1.Wins)
			}
			if us2.Losses != 1 {
				t.Fatalf("expected p2 losses=1 got %d", us2.Losses)
			}
		} else {
			if us2.Wins != 1 {
				t.Fatalf("expected p2 wins=1 got %d", us2.Wins)
			}
			if us1.Losses != 1 {
				t.Fatalf("expected p1 losses=1 got %d", us1.Losses)
			}
		}
	})

	t.Run("invalid-moves", func(t *testing.T) {
		// new game
		g1, _ := mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "a1", BoardSize: 3, WinLength: 3})
		_, _ = mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "a2", BoardSize: 3, WinLength: 3})
		gameID := g1.GameId
		// determine X
		var a1IsX bool
		for _, p := range g1.Players {
			if p.UserId == "a1" && p.Player == pb.Player_PLAYER_X {
				a1IsX = true
			}
		}

		// first move by the right player
		var first, second string
		if a1IsX {
			first, second = "a1", "a2"
		} else {
			first, second = "a2", "a1"
		}
		_, err := gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: first, GameId: gameID, X: 0, Y: 0})
		if err != nil {
			t.Fatalf("unexpected err on first move: %v", err)
		}
		// same player plays again -> expect FailedPrecondition
		_, err = gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: first, GameId: gameID, X: 0, Y: 1})
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("expected FailedPrecondition, got %v", status.Code(err))
		}
		// opponent moves to occupied cell -> InvalidArgument
		_, err = gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: second, GameId: gameID, X: 0, Y: 0})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument for occupied cell, got %v", status.Code(err))
		}
		// out of bounds -> InvalidArgument
		_, err = gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: second, GameId: gameID, X: 99, Y: 99})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("expected InvalidArgument for oob, got %v", status.Code(err))
		}
	})

	t.Run("draw-scenario", func(t *testing.T) {
		// 3x3 draw sequence using explicit X/O mapping to avoid accidental wins
		g1, _ := mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "d1", BoardSize: 3, WinLength: 3})
		_, _ = mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "d2", BoardSize: 3, WinLength: 3})
		gameID := g1.GameId
		// map players to X/O
		var xUser, oUser string
		for _, p := range g1.Players {
			if p.Player == pb.Player_PLAYER_X {
				xUser = p.UserId
			}
			if p.Player == pb.Player_PLAYER_O {
				oUser = p.UserId
			}
		}

		// refresh authoritative mapping from GetGame (in case placeholder state changed)
		if xUser == "" || oUser == "" {
			gs, err := gc.GetGame(ctx, &pb.GetGameRequest{UserId: "d1", GameId: gameID})
			if err == nil {
				for _, p := range gs.Players {
					if p.Player == pb.Player_PLAYER_X {
						xUser = p.UserId
					}
					if p.Player == pb.Player_PLAYER_O {
						oUser = p.UserId
					}
				}
			}
		}
		moves := []struct{ x, y int }{
			{0, 0}, {1, 1}, {2, 2},
			{0, 1}, {0, 2}, {2, 0},
			{1, 0}, {1, 2}, {2, 1},
		}
		for i, m := range moves {
			user := xUser
			if i%2 == 1 {
				user = oUser
			}
			_, err := gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: user, GameId: gameID, X: int32(m.x), Y: int32(m.y), IdempotencyToken: fmt.Sprintf("m-%d", i)})
			if err != nil {
				t.Fatalf("move failed: %v", err)
			}
		}
		// final state
		gs, err := gc.GetGame(ctx, &pb.GetGameRequest{UserId: xUser, GameId: gameID})
		if err != nil {
			t.Fatalf("getgame failed: %v", err)
		}
		if gs.Winner != pb.Winner_WINNER_DRAW {
			t.Fatalf("expected draw, got %v", gs.Winner)
		}
		// stats
		s1, _ := sc.GetUserStats(ctx, &pb.GetUserStatsRequest{UserId: xUser})
		s2, _ := sc.GetUserStats(ctx, &pb.GetUserStatsRequest{UserId: oUser})
		if s1.Draws < 1 || s2.Draws < 1 {
			t.Fatalf("expected draws updated: %v %v", s1, s2)
		}
	})

	t.Run("idempotency", func(t *testing.T) {
		g1, _ := mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "i1", BoardSize: 3, WinLength: 3})
		_, _ = mmc.StartOrJoinGame(ctx, &pb.StartOrJoinRequest{UserId: "i2", BoardSize: 3, WinLength: 3})
		gameID := g1.GameId
		// find which user is X
		var tokenUser string
		for _, p := range g1.Players {
			if p.Player == pb.Player_PLAYER_X {
				tokenUser = p.UserId
			}
		}
		res1, err := gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: tokenUser, GameId: gameID, X: 0, Y: 0, IdempotencyToken: "idem-1"})
		if err != nil {
			t.Fatalf("first move failed: %v", err)
		}
		res2, err := gc.MakeMove(ctx, &pb.MakeMoveRequest{UserId: tokenUser, GameId: gameID, X: 0, Y: 0, IdempotencyToken: "idem-1"})
		if err != nil {
			t.Fatalf("second idempotent move failed: %v", err)
		}
		if res1.GameState == nil || res2.GameState == nil {
			t.Fatalf("missing game state")
		}
		if res1.GameState.UpdatedAtUnix != res2.GameState.UpdatedAtUnix {
			t.Fatalf("expected same snapshot for idempotent retries")
		}
	})
}
