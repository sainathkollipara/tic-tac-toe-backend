package obs

import (
	"context"
	"net/http"
	"time"

	"log"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/exp/slog"
)

// Metrics holds Prometheus metric collectors used by the service.
type Metrics struct {
	GamesCreated  prometheus.Counter
	GamesFinished *prometheus.CounterVec
	MovesTotal    prometheus.Counter
	ActiveGames   prometheus.Gauge
	PendingGames  prometheus.Gauge
	MoveLatency   prometheus.Histogram
}

var MetricsRegistry *Metrics

func init() {
	// register default registry metrics
	MetricsRegistry = &Metrics{
		GamesCreated: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "tictoe_games_created_total",
			Help: "Total number of games created",
		}),
		GamesFinished: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "tictoe_games_finished_total",
			Help: "Total number of finished games by outcome",
		}, []string{"outcome"}),
		MovesTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "tictoe_moves_total",
			Help: "Total number of moves made",
		}),
		ActiveGames: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "tictoe_active_games",
			Help: "Current number of active games",
		}),
		PendingGames: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "tictoe_pending_games",
			Help: "Current number of pending games",
		}),
		MoveLatency: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "tictoe_move_latency_seconds",
			Help:    "Histogram of move handling latency in seconds",
			Buckets: prometheus.DefBuckets,
		}),
	}
	prometheus.MustRegister(MetricsRegistry.GamesCreated)
	prometheus.MustRegister(MetricsRegistry.GamesFinished)
	prometheus.MustRegister(MetricsRegistry.MovesTotal)
	prometheus.MustRegister(MetricsRegistry.ActiveGames)
	prometheus.MustRegister(MetricsRegistry.PendingGames)
	prometheus.MustRegister(MetricsRegistry.MoveLatency)
}

// StartMetricsServer launches an HTTP server exposing /metrics on the given address.
// If the server fails to start, the error is logged but not fatal.
func StartMetricsServer(ctx context.Context, addr string) {
	handler := promhttp.Handler()
	srv := &http.Server{
		Addr:    addr,
		Handler: handler,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("metrics server failed: %v", err)
		}
	}()
	// shutdown when ctx done
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
}

// Simple structured logger helper using slog.
var Logger = slog.Default()

func LogGameCreated(gameID, userID string) {
	Logger.Info("game_created", slog.String("game_id", gameID), slog.String("user_id", userID))
	MetricsRegistry.GamesCreated.Inc()
	MetricsRegistry.PendingGames.Inc()
}

func LogPlayerJoined(gameID, userID string) {
	Logger.Info("player_joined", slog.String("game_id", gameID), slog.String("user_id", userID))
	MetricsRegistry.PendingGames.Dec()
	MetricsRegistry.ActiveGames.Inc()
}

func LogMove(gameID, userID string, x, y int, result string, dur time.Duration) {
	Logger.Info("move_made",
		slog.String("game_id", gameID),
		slog.String("user_id", userID),
		slog.Int("x", x),
		slog.Int("y", y),
		slog.String("result", result),
	)
	MetricsRegistry.MovesTotal.Inc()
	MetricsRegistry.MoveLatency.Observe(dur.Seconds())
}

func LogGameFinished(gameID, outcome string) {
	Logger.Info("game_finished", slog.String("game_id", gameID), slog.String("outcome", outcome))
	MetricsRegistry.GamesFinished.WithLabelValues(outcome).Inc()
	MetricsRegistry.ActiveGames.Dec()
}

func IncPendingGames() { MetricsRegistry.PendingGames.Inc() }
func DecPendingGames() { MetricsRegistry.PendingGames.Dec() }
func IncActiveGames()  { MetricsRegistry.ActiveGames.Inc() }
func DecActiveGames()  { MetricsRegistry.ActiveGames.Dec() }

func IncMoves() { MetricsRegistry.MovesTotal.Inc() }

func ObserveMoveLatency(d time.Duration) { MetricsRegistry.MoveLatency.Observe(d.Seconds()) }
