package ai

import (
	"context"
	"testing"

	"github.com/jackdimarco/shicho/internal/protocol"
)

func TestTacticalPuzzlesAreValidAndMasterSolvesCoreSet(t *testing.T) {
	puzzles := TacticalPuzzles()
	for _, p := range puzzles {
		if _, err := p.BuildBoard(); err != nil {
			t.Fatalf("invalid puzzle %s: %v", p.Name, err)
		}
	}

	master, err := NewBotForDifficulty(protocol.DifficultyMaster, 42)
	if err != nil {
		t.Fatalf("NewBotForDifficulty: %v", err)
	}
	results, err := EvaluatePuzzles(context.Background(), master, puzzles)
	if err != nil {
		t.Fatalf("EvaluatePuzzles: %v", err)
	}

	passed := 0
	for _, r := range results {
		if r.Passed {
			passed++
		} else {
			t.Logf("master missed %s (played %s)", r.Name, r.Played)
		}
	}
	if passed < len(puzzles)-1 {
		t.Fatalf("master solved %d/%d tactical puzzles, want at least %d", passed, len(puzzles), len(puzzles)-1)
	}
}
