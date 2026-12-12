package main

import (
	"encoding/json"
	"testing"

	"github.com/jackdimarco/shicho/internal/protocol"
)

func callRPC(t *testing.T, s *wasmSession, req rpcRequest) rpcResponse {
	t.Helper()
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal req: %v", err)
	}
	out := s.Dispatch(string(raw))
	var resp rpcResponse
	if err := json.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("unmarshal resp %q: %v", out, err)
	}
	return resp
}

func TestWasmSessionLifecycleAndBotMove(t *testing.T) {
	s := newWasmSession()
	cfg := protocol.GameConfig{
		BoardSize:     5,
		CaptureTarget: 3,
		Opening:       protocol.OpeningCrossCut,
		TimeControl:   protocol.TimeControl{Kind: protocol.TimeControlUnlimited},
		HostColor:     protocol.HostColorBlack,
	}

	r := callRPC(t, s, rpcRequest{
		Type:       "new_game",
		Config:     &cfg,
		Difficulty: protocol.DifficultyNovice,
		Seed:       42,
	})
	if !r.OK || r.Snapshot == nil {
		t.Fatalf("new_game failed: %+v", r)
	}
	if r.Snapshot.BoardSize != 5 || len(r.Snapshot.Cells) != 25 || r.Snapshot.Turn != protocol.ColorBlack {
		t.Fatalf("unexpected initial snapshot: %+v", r.Snapshot)
	}

	rPlay := callRPC(t, s, rpcRequest{Type: "play", Point: 0})
	if !rPlay.OK || rPlay.Snapshot.Turn != protocol.ColorWhite || rPlay.Snapshot.LastMove == nil || rPlay.Snapshot.LastMove.Point != 0 {
		t.Fatalf("play failed: %+v", rPlay)
	}

	rBot := callRPC(t, s, rpcRequest{Type: "bot_move"})
	if !rBot.OK || rBot.BotMove == nil || rBot.Snapshot.Turn != protocol.ColorBlack {
		t.Fatalf("bot_move failed: %+v", rBot)
	}

	rResign := callRPC(t, s, rpcRequest{Type: "resign", Player: protocol.ColorBlack})
	if !rResign.OK || rResign.Snapshot.Status != protocol.StatusFinished || rResign.Snapshot.Winner != protocol.ColorWhite {
		t.Fatalf("resign failed: %+v", rResign)
	}
}

func TestWasmSessionReportsIllegalEmptyReasons(t *testing.T) {
	s := newWasmSession()
	cfg := protocol.GameConfig{
		BoardSize:     5,
		CaptureTarget: 10,
		Opening:       protocol.OpeningEmpty,
		TimeControl:   protocol.TimeControl{Kind: protocol.TimeControlUnlimited},
		HostColor:     protocol.HostColorBlack,
	}

	callRPC(t, s, rpcRequest{Type: "new_game", Config: &cfg})
	callRPC(t, s, rpcRequest{Type: "play", Point: 24})
	callRPC(t, s, rpcRequest{Type: "play", Point: 1})
	callRPC(t, s, rpcRequest{Type: "play", Point: 23})
	r := callRPC(t, s, rpcRequest{Type: "play", Point: 5})

	if !r.OK || r.Snapshot == nil {
		t.Fatalf("setup moves failed: %+v", r)
	}
	if reason := r.Snapshot.IllegalEmpty[0]; reason != protocol.IllegalSuicide {
		t.Fatalf("illegalEmpty[0] = %q, want %q", reason, protocol.IllegalSuicide)
	}

	bad := callRPC(t, s, rpcRequest{Type: "play", Point: 0})
	if bad.OK {
		t.Fatalf("expected suicide move to fail")
	}
}
