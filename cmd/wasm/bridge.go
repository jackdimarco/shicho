package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackdimarco/shicho/internal/ai"
	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

type rpcRequest struct {
	Type       string               `json:"type"`
	Config     *protocol.GameConfig `json:"config,omitempty"`
	Difficulty protocol.Difficulty  `json:"difficulty,omitempty"`
	Seed       uint64               `json:"seed,omitempty"`
	Point      int                  `json:"point,omitempty"`
	Player     protocol.Color       `json:"player,omitempty"`
}

type botMoveMeta struct {
	Point       int     `json:"point"`
	Playouts    int     `json:"playouts"`
	WinRate     float64 `json:"winRate"`
	ElapsedMs   float64 `json:"elapsedMs"`
	TacticalHit string  `json:"tacticalHit,omitempty"`
}

type rpcResponse struct {
	OK       bool                   `json:"ok"`
	Error    string                 `json:"error,omitempty"`
	Snapshot *protocol.GameSnapshot `json:"snapshot,omitempty"`
	BotMove  *botMoveMeta           `json:"botMove,omitempty"`
}

type wasmSession struct {
	game       *engine.Game
	bot        *ai.MCTSBot
	difficulty protocol.Difficulty
}

func newWasmSession() *wasmSession {
	return &wasmSession{}
}

func (s *wasmSession) Dispatch(raw string) string {
	var req rpcRequest
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		return marshalResp(rpcResponse{OK: false, Error: fmt.Sprintf("invalid request: %v", err)})
	}

	resp := s.handle(req)
	return marshalResp(resp)
}

func (s *wasmSession) handle(req rpcRequest) rpcResponse {
	switch req.Type {
	case "new_game":
		if req.Config == nil {
			return rpcResponse{OK: false, Error: "missing config"}
		}
		g, err := engine.NewGame(*req.Config)
		if err != nil {
			return rpcResponse{OK: false, Error: err.Error()}
		}
		if req.Difficulty != "" {
			if s.bot == nil || s.difficulty != req.Difficulty {
				bot, err := ai.NewBotForDifficulty(req.Difficulty, req.Seed)
				if err != nil {
					return rpcResponse{OK: false, Error: err.Error()}
				}
				s.bot = bot
				s.difficulty = req.Difficulty
			} else if req.Seed != 0 {
				s.bot.SetSeed(req.Seed)
			}
		}
		s.game = g
		snap := buildSnapshot(s.game)
		return rpcResponse{OK: true, Snapshot: &snap}

	case "snapshot":
		if s.game == nil {
			return rpcResponse{OK: false, Error: "no active game"}
		}
		snap := buildSnapshot(s.game)
		return rpcResponse{OK: true, Snapshot: &snap}

	case "play":
		if s.game == nil {
			return rpcResponse{OK: false, Error: "no active game"}
		}
		b := s.game.Board()
		if req.Point < 0 || req.Point >= b.PointCount() {
			return rpcResponse{OK: false, Error: engine.ErrOutOfBounds.Error()}
		}
		if _, err := s.game.Play(engine.Point(req.Point)); err != nil {
			return rpcResponse{OK: false, Error: err.Error()}
		}
		snap := buildSnapshot(s.game)
		return rpcResponse{OK: true, Snapshot: &snap}

	case "pass":
		if s.game == nil {
			return rpcResponse{OK: false, Error: "no active game"}
		}
		if _, err := s.game.Pass(); err != nil {
			return rpcResponse{OK: false, Error: err.Error()}
		}
		snap := buildSnapshot(s.game)
		return rpcResponse{OK: true, Snapshot: &snap}

	case "resign":
		if s.game == nil {
			return rpcResponse{OK: false, Error: "no active game"}
		}
		if _, err := s.game.Resign(engine.StoneFromColor(req.Player)); err != nil {
			return rpcResponse{OK: false, Error: err.Error()}
		}
		snap := buildSnapshot(s.game)
		return rpcResponse{OK: true, Snapshot: &snap}

	case "timeout":
		if s.game == nil {
			return rpcResponse{OK: false, Error: "no active game"}
		}
		if _, err := s.game.Timeout(engine.StoneFromColor(req.Player)); err != nil {
			return rpcResponse{OK: false, Error: err.Error()}
		}
		snap := buildSnapshot(s.game)
		return rpcResponse{OK: true, Snapshot: &snap}

	case "bot_move":
		if s.game == nil {
			return rpcResponse{OK: false, Error: "no active game"}
		}
		if s.bot == nil {
			return rpcResponse{OK: false, Error: "no bot configured"}
		}
		b := s.game.Board()
		res, err := s.bot.ChooseMove(context.Background(), &b)
		if err != nil {
			return rpcResponse{OK: false, Error: err.Error()}
		}
		if _, err := s.game.Play(res.Move); err != nil {
			return rpcResponse{OK: false, Error: err.Error()}
		}
		pt := int(res.Move)
		if res.Move == engine.PassPoint {
			pt = -1
		}
		snap := buildSnapshot(s.game)
		return rpcResponse{
			OK:       true,
			Snapshot: &snap,
			BotMove: &botMoveMeta{
				Point:       pt,
				Playouts:    res.Playouts,
				WinRate:     res.WinRate,
				ElapsedMs:   float64(res.Elapsed.Nanoseconds()) / 1e6,
				TacticalHit: res.TacticalHit,
			},
		}

	default:
		return rpcResponse{OK: false, Error: fmt.Sprintf("unknown request type %q", req.Type)}
	}
}

func buildSnapshot(g *engine.Game) protocol.GameSnapshot {
	b := g.Board()
	ptCount := b.PointCount()

	cells := make([]int, ptCount)
	illegalEmpty := make(map[int]protocol.IllegalReason)

	for p := range engine.Point(ptCount) {
		st := b.At(p)
		cells[p] = int(st)
		if st == engine.Empty && !b.Finished() {
			err := b.IsLegal(p)
			if errors.Is(err, engine.ErrKo) {
				illegalEmpty[int(p)] = protocol.IllegalKo
			} else if errors.Is(err, engine.ErrSuicide) {
				illegalEmpty[int(p)] = protocol.IllegalSuicide
			}
		}
	}

	hist := g.History()
	var lastMove *protocol.LastMove
	if len(hist) > 0 {
		last := hist[len(hist)-1]
		pt := int(last.Point)
		if last.Point == engine.PassPoint {
			pt = -1
		}
		captured := make([]int, len(last.Captured))
		for i, cp := range last.Captured {
			captured[i] = int(cp)
		}
		lastMove = &protocol.LastMove{
			Player:   last.Player.ProtocolColor(),
			Point:    pt,
			Captured: captured,
		}
	}

	return protocol.GameSnapshot{
		Config:            g.Config(),
		BoardSize:         b.Size(),
		Cells:             cells,
		IllegalEmpty:      illegalEmpty,
		Turn:              b.Turn().ProtocolColor(),
		Captures:          protocol.CaptureScore{Black: b.Captures(engine.Black), White: b.Captures(engine.White)},
		CaptureTarget:     b.CaptureTarget(),
		ConsecutivePasses: b.ConsecutivePasses(),
		MoveCount:         len(hist),
		LastMove:          lastMove,
		Status:            protocol.MatchStatus(g.Status()),
		Winner:            g.Winner().ProtocolColor(),
		EndReason:         protocol.EndReason(g.EndReason()),
	}
}

func marshalResp(r rpcResponse) string {
	b, err := json.Marshal(r)
	if err != nil {
		return `{"ok":false,"error":"marshal failed"}`
	}
	return string(b)
}
