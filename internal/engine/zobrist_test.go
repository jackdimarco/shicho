package engine

import (
	"testing"

	"github.com/jackdimarco/shicho/internal/protocol"
)

func recomputeZobrist(b *Board) uint64 {
	var h uint64
	for p := range Point(b.pointCount) {
		if s := b.cells[p]; s != Empty {
			h ^= zobristStone[s][p]
		}
	}
	if b.koPoint != NoPoint {
		h ^= zobristKo[b.koPoint]
	}
	if b.turn == White {
		h ^= zobristTurn
	}
	return h
}

func TestZobristMatchesFromScratchAcrossRandomPlayouts(t *testing.T) {
	t.Parallel()

	var rng uint64 = 0xcafebabe12345678
	var legalBuf [MaxPoints]Point

	for _, size := range protocol.ValidBoardSizes {
		for _, opening := range []protocol.Opening{protocol.OpeningEmpty, protocol.OpeningCrossCut} {
			for range 25 {
				b, err := NewBoard(size, protocol.MaxCaptureTarget(size), opening)
				if err != nil {
					t.Fatalf("NewBoard: %v", err)
				}
				if b.Zobrist() != recomputeZobrist(&b) {
					t.Fatalf("initial zobrist mismatch")
				}

				for step := range 120 {
					if b.Finished() {
						break
					}
					legal := b.LegalMoves(legalBuf[:0])
					var move Point
					if len(legal) == 0 || step%29 == 28 {
						move = PassPoint
					} else {
						rng ^= rng << 13
						rng ^= rng >> 7
						rng ^= rng << 17
						move = legal[rng%uint64(len(legal))]
					}
					if _, err := b.Play(move); err != nil {
						t.Fatalf("legal move %d failed: %v", move, err)
					}
					if got, want := b.Zobrist(), recomputeZobrist(&b); got != want {
						t.Fatalf("zobrist drift at size=%d step=%d: got %x want %x", size, step, got, want)
					}
				}
			}
		}
	}
}
