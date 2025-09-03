package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/api"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/matchmaker"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/obs"
	"github.com/sainathkollipara/tic-tac-toe-backend/internal/store"
	pb "github.com/sainathkollipara/tic-tac-toe-backend/pkg/pb/api"
	"google.golang.org/grpc"
)

func main() {
	log.Println("tic-tac-toe-backend: starting gRPC server")

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcSrv := grpc.NewServer()

	// create managers
	mm := matchmaker.New()
	mgr := store.NewManager()

	// create services
	mmSvc := api.NewMatchmakingService(mm, mgr)
	gameSvc := api.NewGameService(mgr)
	statsSvc := api.NewStatsService(mgr)

	// register
	pb.RegisterMatchmakingServiceServer(grpcSrv, mmSvc)
	pb.RegisterGameServiceServer(grpcSrv, gameSvc)
	pb.RegisterStatsServiceServer(grpcSrv, statsSvc)

	// graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// start metrics server separate goroutine
	obs.StartMetricsServer(ctx, ":8080")

	go func() {
		<-quit
		log.Println("received shutdown signal")
		cancel()
		// give rpc some time to finish
		time.Sleep(500 * time.Millisecond)
		grpcSrv.GracefulStop()
	}()

	if err := grpcSrv.Serve(lis); err != nil {
		// Serve returns a non-nil error when the server stops.
		select {
		case <-ctx.Done():
			fmt.Println("server stopped")
		default:
			log.Fatalf("gRPC server failed: %v", err)
		}
	}
}
