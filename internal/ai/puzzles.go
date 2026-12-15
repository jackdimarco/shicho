package ai

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

type TacticalPuzzle struct {
	Name        string
	Category    string
	Size        int
	Target      int
	Opening     protocol.Opening
	Moves       []string
	AcceptMoves []string
	RejectMoves []string
}

type PuzzleResult struct {
	Name   string
	Passed bool
	Played string
}

func TacticalPuzzles() []TacticalPuzzle {
	return []TacticalPuzzle{
		{
			Name:        "immediate_capture",
			Category:    "basic",
			Size:        9,
			Target:      1,
			Opening:     protocol.OpeningEmpty,
			Moves:       []string{"E6", "E5", "D5", "A1", "E4", "A2"},
			AcceptMoves: []string{"F5"},
		},
		{
			Name:        "escape_atari",
			Category:    "basic",
			Size:        9,
			Target:      1,
			Opening:     protocol.OpeningEmpty,
			Moves:       []string{"E5", "E6", "A1", "D5", "A2", "E4"},
			AcceptMoves: []string{"F5"},
		},
		{
			Name:        "counter_capture_in_atari",
			Category:    "tactics",
			Size:        9,
			Target:      1,
			Opening:     protocol.OpeningEmpty,
			Moves:       []string{"B9", "A9", "A2", "C9", "A3", "B7"},
			AcceptMoves: []string{"A8"},
		},
		{
			Name:        "double_atari_fork",
			Category:    "tactics",
			Size:        9,
			Target:      1,
			Opening:     protocol.OpeningEmpty,
			Moves:       []string{"D5", "E5", "E6", "D6", "F5", "A1", "C6", "A2"},
			AcceptMoves: []string{"E4", "D7"},
		},
		{
			Name:        "working_ladder_chase",
			Category:    "ladder",
			Size:        9,
			Target:      1,
			Opening:     protocol.OpeningEmpty,
			Moves:       []string{"E6", "D6", "D5", "E8"},
			AcceptMoves: []string{"D7"},
		},
		{
			Name:        "avoid_self_atari_trap",
			Category:    "tactics",
			Size:        7,
			Target:      1,
			Opening:     protocol.OpeningEmpty,
			Moves:       []string{"B6", "A6", "A4", "B7", "C6", "A5", "C5", "B5"},
			RejectMoves: []string{"A7"},
		},
		{
			Name:        "net_geta_trap",
			Category:    "reading",
			Size:        9,
			Target:      1,
			Opening:     protocol.OpeningEmpty,
			Moves:       []string{"E6", "E5", "D5", "F5", "F6", "E4", "D4", "A1", "G5", "A2"},
			AcceptMoves: []string{"E3", "F4"},
		},
		{
			Name:        "edge_squeeze_capture",
			Category:    "reading",
			Size:        7,
			Target:      1,
			Opening:     protocol.OpeningEmpty,
			Moves:       []string{"C6", "D6", "D5", "D7", "E6", "A1"},
			AcceptMoves: []string{"E7", "C7"},
		},
	}
}

func (p TacticalPuzzle) BuildBoard() (engine.Board, error) {
	b, err := engine.NewBoard(p.Size, p.Target, p.Opening)
	if err != nil {
		return engine.Board{}, err
	}
	for _, mv := range p.Moves {
		pt, err := engine.ParseCoord(p.Size, mv)
		if err != nil {
			return engine.Board{}, fmt.Errorf("puzzle %s coord %q: %w", p.Name, mv, err)
		}
		if _, err := b.Play(pt); err != nil {
			return engine.Board{}, fmt.Errorf("puzzle %s play %q: %w", p.Name, mv, err)
		}
	}
	if b.Finished() {
		return engine.Board{}, fmt.Errorf("puzzle %s ended prematurely", p.Name)
	}
	return b, nil
}

func EvaluatePuzzles(ctx context.Context, bot Bot, puzzles []TacticalPuzzle) ([]PuzzleResult, error) {
	out := make([]PuzzleResult, 0, len(puzzles))
	for _, p := range puzzles {
		b, err := p.BuildBoard()
		if err != nil {
			return nil, err
		}
		res, err := bot.ChooseMove(ctx, &b)
		if err != nil {
			return nil, fmt.Errorf("puzzle %s ChooseMove: %w", p.Name, err)
		}
		played := engine.FormatCoord(p.Size, res.Move)
		passed := true
		if len(p.AcceptMoves) > 0 {
			passed = slices.Contains(p.AcceptMoves, played)
		}
		if passed && len(p.RejectMoves) > 0 {
			passed = !slices.Contains(p.RejectMoves, played)
		}
		out = append(out, PuzzleResult{
			Name:   p.Name,
			Passed: passed,
			Played: played,
		})
	}
	return out, nil
}
