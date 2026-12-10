package ai

import (
	"context"
	"testing"
	"time"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

func TestMCTSImmediateWinAndDoublePass(t *testing.T) {
	b := mustBoard(t, 9, 1, protocol.OpeningEmpty)
	playMoves(t, &b,
		"E6", "E5",
		"D5", "A1",
		"E4", "A2",
	)

	bot, err := NewBotForDifficulty(protocol.DifficultyStrong, 42)
	if err != nil {
		t.Fatalf("NewBotForDifficulty: %v", err)
	}
	res, err := bot.ChooseMove(context.Background(), &b)
	if err != nil {
		t.Fatalf("ChooseMove: %v", err)
	}

	want, _ := engine.ParseCoord(9, "F5")
	if res.Move != want || res.TacticalHit != "immediate_win" {
		t.Fatalf("got (%s, %q), want (%s, immediate_win)", engine.FormatCoord(9, res.Move), res.TacticalHit, engine.FormatCoord(9, want))
	}

	b2 := mustBoard(t, 5, 3, protocol.OpeningEmpty)
	playMoves(t, &b2,
		"A4", "A5",
		"B5", "PASS",
	)
	club, err := NewBotForDifficulty(protocol.DifficultyClub, 7)
	if err != nil {
		t.Fatalf("NewBotForDifficulty: %v", err)
	}
	res2, err := club.ChooseMove(context.Background(), &b2)
	if err != nil {
		t.Fatalf("ChooseMove: %v", err)
	}
	if res2.Move != engine.PassPoint {
		t.Fatalf("got %s, want PASS to seal double-pass win", engine.FormatCoord(5, res2.Move))
	}
}

func TestMCTSUrgentThreatDefense(t *testing.T) {
	b := mustBoard(t, 9, 1, protocol.OpeningEmpty)
	playMoves(t, &b,
		"E5", "E6",
		"A1", "D5",
		"A2", "E4",
	)

	bot, err := NewBotForDifficulty(protocol.DifficultyClub, 99)
	if err != nil {
		t.Fatalf("NewBotForDifficulty: %v", err)
	}

	res, err := bot.ChooseMove(context.Background(), &b)
	if err != nil {
		t.Fatalf("ChooseMove: %v", err)
	}

	want, _ := engine.ParseCoord(9, "F5")
	if res.Move != want || res.TacticalHit != "forced_defense" {
		t.Fatalf("got (%s, %q), want (%s, forced_defense)", engine.FormatCoord(9, res.Move), res.TacticalHit, engine.FormatCoord(9, want))
	}
}

func TestMCTSDeterminismWithFixedSeed(t *testing.T) {
	b := mustBoard(t, 7, 5, protocol.OpeningCrossCut)

	opts, err := OptionsForDifficulty(protocol.DifficultyClub)
	if err != nil {
		t.Fatalf("OptionsForDifficulty: %v", err)
	}
	opts.Seed = 123456789
	opts.MaxPlayouts = 300
	opts.MaxDuration = 0

	bot1 := NewMCTSBot(opts)
	bot2 := NewMCTSBot(opts)

	r1, err := bot1.ChooseMove(context.Background(), &b)
	if err != nil {
		t.Fatalf("bot1.ChooseMove: %v", err)
	}
	r2, err := bot2.ChooseMove(context.Background(), &b)
	if err != nil {
		t.Fatalf("bot2.ChooseMove: %v", err)
	}

	if r1.Move != r2.Move || r1.Playouts != r2.Playouts || r1.NodesUsed != r2.NodesUsed || r1.WinRate != r2.WinRate {
		t.Fatalf("non-deterministic search: r1=%+v r2=%+v", r1, r2)
	}
}

func TestMCTSZeroAllocs(t *testing.T) {
	b := mustBoard(t, 9, 10, protocol.OpeningCrossCut)
	opts, err := OptionsForDifficulty(protocol.DifficultyStrong)
	if err != nil {
		t.Fatalf("OptionsForDifficulty: %v", err)
	}
	opts.Seed = 42
	opts.MaxPlayouts = 200
	opts.MaxDuration = 0

	bot := NewMCTSBot(opts)
	ctx := context.Background()

	// Warm up once to avoid one-time runtime/stack growth.
	if _, err := bot.ChooseMove(ctx, &b); err != nil {
		t.Fatalf("warmup ChooseMove: %v", err)
	}

	allocs := testing.AllocsPerRun(5, func() {
		if _, err := bot.ChooseMove(ctx, &b); err != nil {
			t.Fatalf("ChooseMove: %v", err)
		}
	})
	if allocs != 0 {
		t.Fatalf("steady-state ChooseMove allocated %.1f times/run, want 0", allocs)
	}
}

func TestMCTSRespectsDurationCap(t *testing.T) {
	b := mustBoard(t, 9, 10, protocol.OpeningEmpty)
	opts, err := OptionsForDifficulty(protocol.DifficultyMaster)
	if err != nil {
		t.Fatalf("OptionsForDifficulty: %v", err)
	}
	opts.Seed = 11
	opts.MaxPlayouts = 1_000_000
	opts.MaxDuration = 35 * time.Millisecond

	bot := NewMCTSBot(opts)
	res, err := bot.ChooseMove(context.Background(), &b)
	if err != nil {
		t.Fatalf("ChooseMove: %v", err)
	}
	if res.Elapsed > 150*time.Millisecond {
		t.Fatalf("search exceeded duration cap: elapsed=%v cap=%v", res.Elapsed, opts.MaxDuration)
	}
	if res.Playouts == 0 {
		t.Fatalf("expected non-zero playouts before duration cap")
	}
}

func TestClubBeatsGreedyBaseline(t *testing.T) {
	const games = 8
	clubWins := 0

	for g := range games {
		b := mustBoard(t, 7, 5, protocol.OpeningCrossCut)
		club, _ := NewBotForDifficulty(protocol.DifficultyClub, uint64(100+g))
		greedy := NewGreedyBot(uint64(200 + g))

		clubColor := engine.Black
		if g%2 == 1 {
			clubColor = engine.White
		}

		for !b.Finished() {
			var res SearchResult
			var err error
			if b.Turn() == clubColor {
				res, err = club.ChooseMove(context.Background(), &b)
			} else {
				res, err = greedy.ChooseMove(context.Background(), &b)
			}
			if err != nil {
				t.Fatalf("game %d ChooseMove: %v", g, err)
			}
			if _, err := b.Play(res.Move); err != nil {
				t.Fatalf("game %d Play(%s): %v", g, engine.FormatCoord(7, res.Move), err)
			}
		}

		if b.Winner() == clubColor {
			clubWins++
		}
	}

	if clubWins < 6 {
		t.Fatalf("Club won %d/%d against Greedy baseline, want at least 6/8", clubWins, games)
	}
}
