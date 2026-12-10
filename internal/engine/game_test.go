package engine_test

import (
	"errors"
	"testing"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

func TestGameWrapperHistoryResignAndTimeout(t *testing.T) {
	t.Parallel()

	cfg := protocol.GameConfig{
		BoardSize:     5,
		CaptureTarget: 5,
		Opening:       protocol.OpeningEmpty,
		TimeControl:   protocol.TimeControl{Kind: protocol.TimeControlUnlimited},
		HostColor:     protocol.HostColorBlack,
	}
	g, err := engine.NewGame(cfg)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}

	_, _ = g.Play(engine.PointAt(5, 0, 1))
	_, _ = g.Play(engine.PointAt(5, 0, 0))
	res, err := g.Play(engine.PointAt(5, 1, 0))
	if err != nil || res.Captured != 1 {
		t.Fatalf("capture move failed: res=%+v err=%v", res, err)
	}
	hist := g.History()
	if len(hist) != 3 {
		t.Fatalf("history len = %d, want 3", len(hist))
	}
	if len(hist[2].Captured) != 1 || hist[2].Captured[0] != engine.PointAt(5, 0, 0) {
		t.Fatalf("captured coords = %v, want [%d]", hist[2].Captured, engine.PointAt(5, 0, 0))
	}

	if _, err := g.Resign(engine.Empty); !errors.Is(err, engine.ErrInvalidPlayer) {
		t.Fatalf("Resign(Empty) = %v, want ErrInvalidPlayer", err)
	}
	rRes, err := g.Resign(engine.White)
	if err != nil || rRes.Winner != engine.Black || rRes.EndReason != engine.EndReasonResign {
		t.Fatalf("Resign(White) = %+v, err=%v", rRes, err)
	}
	if _, err := g.Play(engine.PointAt(5, 2, 2)); !errors.Is(err, engine.ErrGameOver) {
		t.Fatalf("Play after resign = %v, want ErrGameOver", err)
	}

	g2, _ := engine.NewGame(cfg)
	tRes, err := g2.Timeout(engine.Black)
	if err != nil || tRes.Winner != engine.White || tRes.EndReason != engine.EndReasonTimeout {
		t.Fatalf("Timeout(Black) = %+v, err=%v", tRes, err)
	}
}
