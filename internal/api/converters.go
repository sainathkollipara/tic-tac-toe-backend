package api

import (
	"time"

	"github.com/sainathkollipara/tic-tac-toe-backend/internal/game"
	pb "github.com/sainathkollipara/tic-tac-toe-backend/pkg/pb/api"
)

func playerDomainToPB(p game.Player) pb.Player {
	switch p {
	case game.PlayerX:
		return pb.Player_PLAYER_X
	case game.PlayerO:
		return pb.Player_PLAYER_O
	case game.PlayerNone:
		return pb.Player_PLAYER_NONE
	default:
		return pb.Player_PLAYER_UNSPECIFIED
	}
}

func winnerDomainToPB(p game.Player) pb.Winner {
	switch p {
	case game.PlayerX:
		return pb.Winner_WINNER_X
	case game.PlayerO:
		return pb.Winner_WINNER_O
	case game.PlayerNone:
		return pb.Winner_WINNER_DRAW
	default:
		return pb.Winner_WINNER_UNSPECIFIED
	}
}

func stateDomainToPB(s game.GameState) pb.GameStateEnum {
	switch s {
	case game.StatePending:
		return pb.GameStateEnum_PENDING
	case game.StateActive:
		return pb.GameStateEnum_ACTIVE
	case game.StateFinished:
		return pb.GameStateEnum_FINISHED
	default:
		return pb.GameStateEnum_GAME_STATE_UNSPECIFIED
	}
}

func GameToSummary(g *game.Game) *pb.GameSummary {
	if g == nil {
		return &pb.GameSummary{}
	}
	players := []*pb.PlayerInfo{}
	if g.PlayerXID != "" {
		players = append(players, &pb.PlayerInfo{UserId: g.PlayerXID, Player: pb.Player_PLAYER_X})
	}
	if g.PlayerOID != "" {
		players = append(players, &pb.PlayerInfo{UserId: g.PlayerOID, Player: pb.Player_PLAYER_O})
	}
	return &pb.GameSummary{
		GameId:    g.ID,
		Players:   players,
		State:     stateDomainToPB(g.State),
		BoardSize: int32(g.BoardSize),
		WinLength: int32(g.WinLength),
	}
}

func GameToState(g *game.Game) *pb.GameState {
	if g == nil {
		return &pb.GameState{}
	}
	// flatten board row-major
	board := make([]pb.Player, 0, g.BoardSize*g.BoardSize)
	for r := 0; r < g.BoardSize; r++ {
		for c := 0; c < g.BoardSize; c++ {
			board = append(board, playerDomainToPB(g.Board[r][c]))
		}
	}
	players := []*pb.PlayerInfo{}
	if g.PlayerXID != "" {
		players = append(players, &pb.PlayerInfo{UserId: g.PlayerXID, Player: pb.Player_PLAYER_X})
	}
	if g.PlayerOID != "" {
		players = append(players, &pb.PlayerInfo{UserId: g.PlayerOID, Player: pb.Player_PLAYER_O})
	}

	return &pb.GameState{
		GameId:        g.ID,
		BoardSize:     int32(g.BoardSize),
		Board:         board,
		CurrentTurn:   playerDomainToPB(g.CurrentTurn),
		Winner:        winnerDomainToPB(g.Winner),
		State:         stateDomainToPB(g.State),
		Players:       players,
		UpdatedAtUnix: time.Now().Unix(),
	}
}

func GameToEvent(g *game.Game) *pb.GameEvent {
	return &pb.GameEvent{
		Type:          pb.GameEventType_EVENT_STATE,
		Snapshot:      GameToState(g),
		TimestampUnix: time.Now().Unix(),
	}
}
