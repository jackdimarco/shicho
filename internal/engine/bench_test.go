package engine_test

import (
	"testing"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

func TestHotPathZeroAllocs(t *testing.T) {
	base, err := engine.NewBoard(9, 10, protocol.OpeningCrossCut)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}

	var legalBuf [engine.MaxPoints]engine.Point
	allocs := testing.AllocsPerRun(500, func() {
		b := base
		for step := range 24 {
			if b.Finished() {
				break
			}
			legal := b.LegalMoves(legalBuf[:0])
			if len(legal) == 0 {
				_, _ = b.Pass()
				continue
			}
			_, _ = b.Play(legal[(step*7)%len(legal)])
		}
	})

	if allocs != 0 {
		t.Fatalf("hot path allocated %.2f allocs/run, want 0", allocs)
	}
}

func BenchmarkPlayout9x9(b *testing.B) {
	base, _ := engine.NewBoard(9, 10, protocol.OpeningEmpty)
	var legalBuf [engine.MaxPoints]engine.Point
	var rng uint64 = 0x123456789abcdef0

	b.ReportAllocs()
	for b.Loop() {
		board := base
		for !board.Finished() {
			legal := board.LegalMoves(legalBuf[:0])
			if len(legal) == 0 {
				_, _ = board.Pass()
				continue
			}
			rng ^= rng << 13
			rng ^= rng >> 7
			rng ^= rng << 17
			_, _ = board.Play(legal[rng%uint64(len(legal))])
		}
	}
}

func BenchmarkPlayout13x13(b *testing.B) {
	base, _ := engine.NewBoard(13, 10, protocol.OpeningEmpty)
	var legalBuf [engine.MaxPoints]engine.Point
	var rng uint64 = 0x123456789abcdef0

	b.ReportAllocs()
	for b.Loop() {
		board := base
		for !board.Finished() {
			legal := board.LegalMoves(legalBuf[:0])
			if len(legal) == 0 {
				_, _ = board.Pass()
				continue
			}
			rng ^= rng << 13
			rng ^= rng >> 7
			rng ^= rng << 17
			_, _ = board.Play(legal[rng%uint64(len(legal))])
		}
	}
}
