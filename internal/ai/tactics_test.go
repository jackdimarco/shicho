package ai

import (
	"testing"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

func TestImmediateWinAndThreatDefense(t *testing.T) {
	b := mustBoard(t, 9, 1, protocol.OpeningEmpty)
	playMoves(t, &b,
		"E6", "E5",
		"D5", "A1",
		"E4", "A2",
	)

	legal := b.LegalMoves(nil)
	winPt, ok := findImmediateWin(&b, legal)
	want, _ := engine.ParseCoord(9, "F5")
	if !ok || winPt != want {
		t.Fatalf("findImmediateWin = (%s, %v), want (%s, true)", engine.FormatCoord(9, winPt), ok, engine.FormatCoord(9, want))
	}

	b2 := mustBoard(t, 9, 1, protocol.OpeningEmpty)
	playMoves(t, &b2,
		"E5", "E6",
		"A1", "D5",
		"A2", "E4",
	)
	legal2 := b2.LegalMoves(nil)
	defenses, urgent := filterThreatDefenses(&b2, legal2, nil)
	if !urgent || len(defenses) != 1 || defenses[0] != want {
		t.Fatalf("filterThreatDefenses = (%v, %v), want ([%s], true)", defenses, urgent, engine.FormatCoord(9, want))
	}
}

func TestMovePriorsRankCapturesAndLaddersAboveSelfAtari(t *testing.T) {
	b := mustBoard(t, 9, 10, protocol.OpeningEmpty)
	playMoves(t, &b,
		"C8", "C7",
		"B7", "E8",
		"D6", "B9",
	)

	legal := b.LegalMoves(nil)
	var lr ladderReader
	priors := computeMovePriors(&b, legal, engine.NoPoint, &lr, true, nil)
	if len(priors) != len(legal) {
		t.Fatalf("priors len = %d, legal len = %d", len(priors), len(legal))
	}

	priorOf := func(coord string) float32 {
		pt, err := engine.ParseCoord(9, coord)
		if err != nil {
			t.Fatalf("ParseCoord(%q): %v", coord, err)
		}
		for i, mv := range legal {
			if mv == pt {
				return priors[i]
			}
		}
		t.Fatalf("move %s not in legal list", coord)
		return 0
	}

	ladderChase := priorOf("D7")
	selfAtariCorner := priorOf("A9")
	isolatedFar := priorOf("J1")

	if ladderChase <= selfAtariCorner {
		t.Fatalf("expected ladder chase D7 (%.2f) > self-atari A9 (%.2f)", ladderChase, selfAtariCorner)
	}
	if ladderChase <= isolatedFar {
		t.Fatalf("expected ladder chase D7 (%.2f) > isolated J1 (%.2f)", ladderChase, isolatedFar)
	}
}

func TestHeavyPlayoutCompletesLegally(t *testing.T) {
	b := mustBoard(t, 7, 5, protocol.OpeningCrossCut)
	rng := newFastRNG(42)
	last := engine.NoPoint

	for plies := 0; !b.Finished() && plies < 200; plies++ {
		mv := selectHeavyPlayoutMove(&b, last, &rng)
		if _, err := b.Play(mv); err != nil {
			t.Fatalf("ply %d: Play(%s) failed: %v", plies, engine.FormatCoord(7, mv), err)
		}
		last = mv
	}
}
