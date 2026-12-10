package ai

import (
	"testing"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

func mustBoard(t *testing.T, size, target int, opening protocol.Opening) engine.Board {
	t.Helper()
	b, err := engine.NewBoard(size, target, opening)
	if err != nil {
		t.Fatalf("NewBoard(%d, %d, %s): %v", size, target, opening, err)
	}
	return b
}

func playMoves(t *testing.T, b *engine.Board, coords ...string) {
	t.Helper()
	for _, c := range coords {
		p, err := engine.ParseCoord(b.Size(), c)
		if err != nil {
			t.Fatalf("ParseCoord(%q): %v", c, err)
		}
		if _, err := b.Play(p); err != nil {
			t.Fatalf("Play(%q): %v", c, err)
		}
	}
}

func TestLadderReaderWorkingAndBroken(t *testing.T) {
	b := mustBoard(t, 9, 10, protocol.OpeningEmpty)
	playMoves(t, &b,
		"C8", "C7",
		"B7", "E8",
		"D6", "H2",
	)

	var lr ladderReader
	target, _ := engine.ParseCoord(9, "C7")

	chasePt, ok := lr.FindChaseMove(&b, target)
	if !ok {
		t.Fatalf("expected working ladder capture on C7")
	}
	wantChase, _ := engine.ParseCoord(9, "D7")
	if chasePt != wantChase {
		t.Fatalf("got chase move %s, want %s", engine.FormatCoord(9, chasePt), engine.FormatCoord(9, wantChase))
	}

	afterAtari := b
	if _, err := afterAtari.Play(chasePt); err != nil {
		t.Fatalf("Play(%s): %v", engine.FormatCoord(9, chasePt), err)
	}
	if lr.CanEscape(&afterAtari, target) {
		t.Fatalf("expected C7 to fail ladder escape after D7")
	}

	broken := mustBoard(t, 9, 10, protocol.OpeningEmpty)
	playMoves(t, &broken,
		"C8", "C7",
		"B7", "E8",
		"D6", "A6",
	)
	if pt, ok := lr.FindChaseMove(&broken, target); ok {
		t.Fatalf("expected broken ladder with breaker at A6, but got chase move %s", engine.FormatCoord(9, pt))
	}

	afterAtariBroken := broken
	if _, err := afterAtariBroken.Play(wantChase); err != nil {
		t.Fatalf("Play(D7): %v", err)
	}
	if !lr.CanEscape(&afterAtariBroken, target) {
		t.Fatalf("expected C7 to escape when ladder breaker at A6 is present")
	}
}

func TestResultingLibertyCount(t *testing.T) {
	b := mustBoard(t, 5, 10, protocol.OpeningEmpty)
	playMoves(t, &b, "E1", "B5")

	a5, _ := engine.ParseCoord(5, "A5")
	if got := resultingLibertyCount(&b, a5); got != 1 {
		t.Fatalf("corner A5 next to White B5: got %d liberties, want 1", got)
	}

	c3, _ := engine.ParseCoord(5, "C3")
	if got := resultingLibertyCount(&b, c3); got != 4 {
		t.Fatalf("open center C3: got %d liberties, want 4", got)
	}
}
