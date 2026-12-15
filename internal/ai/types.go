package ai

import (
	"context"
	"fmt"
	"time"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

const (
	defaultMaxNodes = 120_000
)

type Bot interface {
	ChooseMove(ctx context.Context, board *engine.Board) (SearchResult, error)
}

type SearchResult struct {
	Move        engine.Point
	Playouts    int
	WinRate     float64
	NodesUsed   int
	Elapsed     time.Duration
	TacticalHit string
}

type SearchOptions struct {
	Difficulty       protocol.Difficulty
	MaxPlayouts      int
	MaxDuration      time.Duration
	MaxNodes         int
	Seed             uint64
	UseRootTactics   bool
	UseThreatDefense bool
	UseHeavyPlayouts bool
	UseRAVE          bool
	UsePriors        bool
	UseLadder        bool
	Temperature      float64
	ExplorationC     float64
	RaveEquiv        float64
	PriorWeight      float64
	ExpandThreshold  uint32
}

func OptionsForDifficulty(d protocol.Difficulty) (SearchOptions, error) {
	switch d {
	case protocol.DifficultyNovice:
		return SearchOptions{
			Difficulty:       d,
			MaxPlayouts:      150,
			MaxDuration:      30 * time.Millisecond,
			MaxNodes:         8_000,
			UseRootTactics:   true,
			UseThreatDefense: false,
			UseHeavyPlayouts: false,
			UseRAVE:          false,
			UsePriors:        false,
			UseLadder:        false,
			Temperature:      1.0,
			ExplorationC:     1.15,
			RaveEquiv:        300,
			PriorWeight:      0,
			ExpandThreshold:  2,
		}, nil
	case protocol.DifficultyClub:
		return SearchOptions{
			Difficulty:       d,
			MaxPlayouts:      350,
			MaxDuration:      50 * time.Millisecond,
			MaxNodes:         16_000,
			UseRootTactics:   true,
			UseThreatDefense: true,
			UseHeavyPlayouts: true,
			UseRAVE:          false,
			UsePriors:        false,
			UseLadder:        false,
			Temperature:      0.45,
			ExplorationC:     0.65,
			RaveEquiv:        300,
			PriorWeight:      0,
			ExpandThreshold:  2,
		}, nil
	case protocol.DifficultyStrong:
		return SearchOptions{
			Difficulty:       d,
			MaxPlayouts:      2_200,
			MaxDuration:      160 * time.Millisecond,
			MaxNodes:         64_000,
			UseRootTactics:   true,
			UseThreatDefense: true,
			UseHeavyPlayouts: true,
			UseRAVE:          true,
			UsePriors:        true,
			UseLadder:        true,
			Temperature:      0.45,
			ExplorationC:     0.22,
			RaveEquiv:        900,
			PriorWeight:      9.0,
			ExpandThreshold:  2,
		}, nil
	case protocol.DifficultyMaster:
		return SearchOptions{
			Difficulty:       d,
			MaxPlayouts:      22_000,
			MaxDuration:      550 * time.Millisecond,
			MaxNodes:         defaultMaxNodes,
			UseRootTactics:   true,
			UseThreatDefense: true,
			UseHeavyPlayouts: true,
			UseRAVE:          true,
			UsePriors:        true,
			UseLadder:        true,
			Temperature:      0,
			ExplorationC:     0.15,
			RaveEquiv:        1_200,
			PriorWeight:      14.0,
			ExpandThreshold:  3,
		}, nil
	default:
		return SearchOptions{}, fmt.Errorf("unknown difficulty %q", d)
	}
}
