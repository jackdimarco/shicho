package engine_test

import (
	"testing"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

func FuzzPlaySequence(f *testing.F) {
	f.Add(uint8(0), uint8(0), []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
	f.Add(uint8(1), uint8(1), []byte{12, 13, 14, 20, 21, 22, 0, 1, 2, 255})
	f.Add(uint8(2), uint8(0), []byte{40, 41, 31, 49, 39, 42, 32, 50, 40})
	f.Add(uint8(3), uint8(1), []byte{84, 85, 71, 97, 83, 86, 72, 98, 10})

	sizes := protocol.ValidBoardSizes

	f.Fuzz(func(t *testing.T, sizeIdx uint8, openingIdx uint8, moves []byte) {
		size := sizes[int(sizeIdx)%len(sizes)]
		opening := protocol.OpeningEmpty
		if openingIdx&1 == 1 {
			opening = protocol.OpeningCrossCut
		}
		target := protocol.MaxCaptureTarget(size)

		b, err := engine.NewBoard(size, target, opening)
		if err != nil {
			t.Fatalf("NewBoard: %v", err)
		}
		assertBoardInvariants(t, &b)

		initialStones := b.StonesOnBoard()
		nonPassPlaced := 0
		var legalBuf [engine.MaxPoints]engine.Point

		for _, raw := range moves {
			if b.Finished() {
				break
			}

			var move engine.Point
			if raw == 255 {
				move = engine.PassPoint
			} else if raw&1 == 0 {
				move = engine.Point(int(raw>>1) % b.PointCount())
			} else {
				legal := b.LegalMoves(legalBuf[:0])
				if len(legal) == 0 {
					move = engine.PassPoint
				} else {
					move = legal[int(raw>>1)%len(legal)]
				}
			}

			prevZobrist := b.Zobrist()
			_, err := b.Play(move)
			if err != nil {
				if b.Zobrist() != prevZobrist {
					t.Fatalf("failed Play mutated Zobrist hash")
				}
				continue
			}

			if move != engine.PassPoint {
				nonPassPlaced++
			}

			totalCaps := b.Captures(engine.Black) + b.Captures(engine.White)
			if b.StonesOnBoard()+totalCaps != initialStones+nonPassPlaced {
				t.Fatalf("stone conservation violated: onBoard=%d caps=%d init=%d placed=%d",
					b.StonesOnBoard(), totalCaps, initialStones, nonPassPlaced)
			}

			assertBoardInvariants(t, &b)
		}
	})
}
