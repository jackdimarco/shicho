package ai

import (
	"context"
	"testing"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

func mustBenchBoard(b *testing.B, size, target int, opening protocol.Opening) engine.Board {
	b.Helper()
	board, err := engine.NewBoard(size, target, opening)
	if err != nil {
		b.Fatalf("NewBoard: %v", err)
	}
	return board
}

func BenchmarkMCTSChooseMove(b *testing.B) {
	cases := []struct {
		name     string
		size     int
		target   int
		opening  protocol.Opening
		diff     protocol.Difficulty
		playouts int
	}{
		{"9x9_novice_150", 9, 10, protocol.OpeningCrossCut, protocol.DifficultyNovice, 150},
		{"9x9_club_350", 9, 10, protocol.OpeningCrossCut, protocol.DifficultyClub, 350},
		{"9x9_strong_1000", 9, 10, protocol.OpeningCrossCut, protocol.DifficultyStrong, 1000},
		{"7x7_club_350", 7, 5, protocol.OpeningCrossCut, protocol.DifficultyClub, 350},
		{"13x13_club_350", 13, 10, protocol.OpeningCrossCut, protocol.DifficultyClub, 350},
	}

	ctx := context.Background()
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			board := mustBenchBoard(b, tc.size, tc.target, tc.opening)
			opts, err := OptionsForDifficulty(tc.diff)
			if err != nil {
				b.Fatalf("OptionsForDifficulty: %v", err)
			}
			opts.Seed = 42
			opts.MaxPlayouts = tc.playouts
			opts.MaxDuration = 0
			bot := NewMCTSBot(opts)

			if _, err := bot.ChooseMove(ctx, &board); err != nil {
				b.Fatalf("warmup ChooseMove: %v", err)
			}

			var totalPlayouts int64
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				bot.SetSeed(uint64(100 + i))
				res, err := bot.ChooseMove(ctx, &board)
				if err != nil {
					b.Fatalf("ChooseMove: %v", err)
				}
				totalPlayouts += int64(res.Playouts)
			}
			b.StopTimer()
			if secs := b.Elapsed().Seconds(); secs > 0 {
				b.ReportMetric(float64(totalPlayouts)/secs, "playouts/s")
			}
		})
	}
}

func BenchmarkGreedyAndRandomChooseMove(b *testing.B) {
	board := mustBenchBoard(b, 9, 10, protocol.OpeningCrossCut)
	ctx := context.Background()

	b.Run("9x9_greedy", func(b *testing.B) {
		bot := NewGreedyBot(42)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := bot.ChooseMove(ctx, &board); err != nil {
				b.Fatalf("ChooseMove: %v", err)
			}
		}
	})

	b.Run("9x9_random", func(b *testing.B) {
		bot := NewRandomBot(42)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := bot.ChooseMove(ctx, &board); err != nil {
				b.Fatalf("ChooseMove: %v", err)
			}
		}
	})
}

func BenchmarkLadderReader(b *testing.B) {
	working := mustBenchBoard(b, 9, 1, protocol.OpeningEmpty)
	for _, coord := range []string{"E6", "D6", "D5"} {
		pt, err := engine.ParseCoord(9, coord)
		if err != nil {
			b.Fatalf("ParseCoord %s: %v", coord, err)
		}
		if _, err := working.Play(pt); err != nil {
			b.Fatalf("Play %s: %v", coord, err)
		}
	}
	targetPt, _ := engine.ParseCoord(9, "D6")

	var lr ladderReader
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = lr.FindChaseMove(&working, targetPt)
	}
}

func BenchmarkHeavyVsLightPlayoutMove(b *testing.B) {
	board := mustBenchBoard(b, 9, 10, protocol.OpeningCrossCut)
	lastMove, _ := engine.ParseCoord(9, "E5")

	b.Run("heavy", func(b *testing.B) {
		rng := newFastRNG(42)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = selectHeavyPlayoutMove(&board, lastMove, &rng)
		}
	})

	b.Run("light", func(b *testing.B) {
		rng := newFastRNG(42)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = selectLightPlayoutMove(&board, lastMove, &rng)
		}
	})
}
