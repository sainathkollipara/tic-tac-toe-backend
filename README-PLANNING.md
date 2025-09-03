# README – Work Breakdown & Task Planning

This document explains how the **Tic-Tac-Toe backend assignment** is broken down into tasks and organized into two sprints. The goal is to approach the project as if it were a real-world delivery: incremental progress, clear ownership, and logical grouping of functionality.

---

## 📌 Epic: Tic-Tac-Toe Backend (Go, gRPC)

The work is divided into **two sprints**:

* **Sprint 1**: Establish the foundations (API contracts, domain model, core gameplay).
* **Sprint 2**: Add user-facing improvements (stats, observability, acceptance tests, documentation).

This split ensures that the team can demo a playable game as early as possible, while reserving time for polish and production-grade concerns in the second sprint.

---

## 🚀 Sprint 1 – Foundations & Core Gameplay

1. **Define API contracts (protobuf)**

   * Design `.proto` files for Matchmaking, Game, and Stats services.
   * Generate Go stubs and validate the API surface.
   * This establishes the system boundary before coding business logic.

2. **Domain model & rules engine**

   * Define core structs (`Game`, `Player`, `Move`).
   * Implement configurable board size and winning length.
   * Add winner detection logic (rows, columns, diagonals).
   * Write unit tests to ensure correctness early.

3. **Matchmaking logic**

   * Implement per-variant queues for pending games.
   * Support `StartOrJoin` (auto-match) and `Join` (explicit join).
   * Handle duplicate join attempts gracefully.

4. **Game lifecycle & turns**

   * Manage moves with actor/mutex model.
   * Enforce turn order and validate legality of moves.
   * Handle win/draw transitions.
   * Support idempotency tokens for retry-safe operations.

**Sprint 1 Goal**: Deliver an end-to-end playable game with in-memory state, matchmaking, and turn-based gameplay.

---

## ⚡ Sprint 2 – User Experience & Reliability

5. **Stats tracking**

   * Track per-user statistics (`wins, losses, draws`).
   * Update stats at the end of each game.
   * Provide API to retrieve stats.

6. **gRPC server wiring**

   * Connect service definitions to domain logic.
   * Implement `Watch` streaming for real-time updates.
   * Add graceful shutdown handling with contexts.

7. **Acceptance tests**

   * Write end-to-end tests simulating two real players.
   * Cover happy path, invalid moves, draw scenarios, and retries.

8. **Observability & polish**

   * Add structured logging for game and user actions.
   * Integrate Prometheus metrics (games created, outcomes, moves).
   * Ensure linting and formatting compliance.

9. **Documentation (README)**

   * Document build/run steps.
   * Provide usage examples (via grpcurl or curl).
   * Summarize design choices and tradeoffs.

**Sprint 2 Goal**: Deliver a production-grade system with observability, testing, documentation, and user-facing polish.

---

## 🏁 Summary

* The tasks are grouped into two logical sprints.
* **Sprint 1** focuses on delivering core functionality quickly.
* **Sprint 2** focuses on production-readiness, observability, and polish.
* Each task is scoped to be self-contained and testable, making the work approachable for parallel contribution in a team setting.

---