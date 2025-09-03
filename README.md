# Tic-Tac-Toe Backend (gRPC)

A focused gRPC backend implementing a turn-based Tic-Tac-Toe game (in-memory only). Key points:

- Configurable board size and win length per match.
- In-memory state (no DB, no auth) — designed for the assignment and easy review.
- Includes structured logging and Prometheus metrics for observability.

---

## Quickstart

Prerequisites: Go (1.21+ recommended) and `grpcurl` for manual testing.

Install dependencies:

```bash
go mod tidy
```

Build server:

```bash
go build ./cmd/server
```

Run server:

```bash
# gRPC endpoint :50051, metrics on :8080
go run ./cmd/server
```

Endpoints:

- gRPC: localhost:50051
- Prometheus metrics: http://localhost:8080/metrics

---

## Minimal usage examples (grpcurl)

Use `-proto api/tictactoe.proto` if the server doesn't enable reflection. These minimal examples are runnable as-is.

1) Start or join (auto-match):

```bash
grpcurl -plaintext -proto api/tictactoe.proto -d '{"userId":"p1","boardSize":3,"winLength":3}' localhost:50051 tictoe.v1.MatchmakingService/StartOrJoinGame
```

2) Start or join second player (joins same game):

```bash
grpcurl -plaintext -proto api/tictactoe.proto -d '{"userId":"p2","boardSize":3,"winLength":3}' localhost:50051 tictoe.v1.MatchmakingService/StartOrJoinGame
```

Note: capture the returned `gameId` from the first call and use it in the MakeMove example below.

3) Make a move (replace <GID> with returned gameId):

```bash
grpcurl -plaintext -proto api/tictactoe.proto -d '{"gameId":"<GID>","userId":"p1","x":0,"y":0,"idempotencyToken":"tok-1"}' localhost:50051 tictoe.v1.GameService/MakeMove
```

4) Watch a game (streaming snapshot updates):

```bash
grpcurl -plaintext -proto api/tictactoe.proto -d '{"userId":"p1","gameId":"<GID>"}' localhost:50051 tictoe.v1.GameService/WatchGame
```

5) Get user stats:

```bash
grpcurl -plaintext -proto api/tictactoe.proto -d '{"userId":"p1"}' localhost:50051 tictoe.v1.StatsService/GetUserStats
```

---

## Tests

Run unit and acceptance tests (race detector):

```bash
go test ./... -race
```

Acceptance tests use `bufconn` for deterministic in-process gRPC testing.

---

## Design choices & tradeoffs

- Assignment-focused: this implementation intentionally omits DBs and auth to keep the scope reviewable and testable. The code is intentionally opinionated toward clarity and correctness for the exercise.

- gRPC + streaming (`WatchGame`): streaming provides low-latency server-to-client updates without polling. It simplifies client logic for real-time UIs.

- In-memory state: simple and fast for the assignment. Persisting to a DB or distributed store would be required for multi-node durability.

- Concurrency model — per-game mutexes (choice):
  - I chose per-game `sync.Mutex` for simplicity and testability. It guarantees serialized move handling with minimal complexity.
  - Tradeoff: an actor model (single goroutine per game, message queue) can offer better scalability and reduced contention at large scale, but adds complexity (lifecycle, backpressure, retries).

- Idempotency: clients provide `idempotencyToken` for retry-safe moves; the server stores recent snapshots keyed by (game, user, token).

- Observability: structured logs include `game_id` and `user_id` fields; Prometheus metrics expose game/move counts and move latency.

- Scalability story: to scale beyond one node, shard games by `game_id` and route requests to the owning shard; consider a shared persistent store or leader-election for cross-node coordination.

---

## Files of interest

- `api/tictactoe.proto` — protobuf service definitions
- `cmd/server` — server entrypoint
- `internal/game` — domain model and rules engine
- `internal/matchmaker` — matchmaking logic
- `internal/store` — game lifecycle, idempotency, per-user stats
- `internal/api` — gRPC service implementations
- `internal/obs` — logging and Prometheus metrics helpers
- `tests` — acceptance/integration tests

---

Contributions welcome. Keep changes small, documented, and well-tested.
