package ai

import (
	"context"
	"time"

	"github.com/jackdimarco/shicho/internal/engine"
)

type GreedyBot struct {
	rng      fastRNG
	seed     uint64
	legalBuf [engine.MaxPoints]engine.Point
}

func NewGreedyBot(seed uint64) *GreedyBot {
	s := seed
	if s == 0 {
		s = uint64(time.Now().UnixNano())
	}
	return &GreedyBot{
		rng:  newFastRNG(s),
		seed: seed,
	}
}

func (g *GreedyBot) SetSeed(seed uint64) {
	g.seed = seed
	if seed == 0 {
		seed = uint64(time.Now().UnixNano())
	}
	g.rng.Seed(seed)
}

func (g *GreedyBot) ChooseMove(_ context.Context, board *engine.Board) (SearchResult, error) {
	if board.Finished() {
		return SearchResult{}, engine.ErrGameOver
	}
	start := time.Now()

	mover := board.Turn()
	opp := mover.Opponent()
	if board.ConsecutivePasses() == 1 && board.Captures(mover) > board.Captures(opp) {
		return SearchResult{Move: engine.PassPoint, WinRate: 1.0, Elapsed: time.Since(start)}, nil
	}

	legal := board.LegalMoves(g.legalBuf[:0])
	if len(legal) == 0 {
		return SearchResult{Move: engine.PassPoint, WinRate: 0.5, Elapsed: time.Since(start)}, nil
	}

	bestMove := legal[0]
	bestScore := -1e9
	size := board.Size()
	center := float64(size-1) / 2.0

	for _, p := range legal {
		score := 0.0
		gain := moveCaptureGain(board, p)
		resLibs := resultingLibertyCount(board, p)

		if gain > 0 {
			score += 1000.0 + float64(gain)*50.0
		}

		nbs, count := board.Neighbors(p)
		adjEnemy := 0
		for i := range count {
			nb := nbs[i]
			c := board.At(nb)
			if c == opp {
				adjEnemy++
				if board.LibertyCount(nb) == 2 && resLibs >= 2 {
					score += 200.0 + float64(board.ChainSize(nb))*15.0
				}
			} else if c == mover {
				if board.LibertyCount(nb) == 1 && (resLibs >= 2 || gain > 0) {
					score += 350.0 + float64(board.ChainSize(nb))*20.0
				}
			}
		}

		if gain == 0 && resLibs <= 1 {
			score -= 500.0
		} else {
			score += float64(adjEnemy)*25.0 + float64(resLibs)*5.0
		}

		r, c := engine.RowCol(size, p)
		score -= (absFloat(float64(r)-center) + absFloat(float64(c)-center)) * 1.5
		score += g.rng.Float64() * 0.5

		if score > bestScore {
			bestScore = score
			bestMove = p
		}
	}

	return SearchResult{
		Move:    bestMove,
		WinRate: 0.5,
		Elapsed: time.Since(start),
	}, nil
}

type RandomBot struct {
	rng      fastRNG
	legalBuf [engine.MaxPoints]engine.Point
}

func NewRandomBot(seed uint64) *RandomBot {
	s := seed
	if s == 0 {
		s = uint64(time.Now().UnixNano())
	}
	return &RandomBot{rng: newFastRNG(s)}
}

func (r *RandomBot) SetSeed(seed uint64) {
	if seed == 0 {
		seed = uint64(time.Now().UnixNano())
	}
	r.rng.Seed(seed)
}

func (r *RandomBot) ChooseMove(_ context.Context, board *engine.Board) (SearchResult, error) {
	if board.Finished() {
		return SearchResult{}, engine.ErrGameOver
	}
	start := time.Now()
	legal := board.LegalMoves(r.legalBuf[:0])
	if len(legal) == 0 {
		return SearchResult{Move: engine.PassPoint, WinRate: 0.5, Elapsed: time.Since(start)}, nil
	}
	pick := legal[r.rng.Intn(len(legal))]
	return SearchResult{Move: pick, WinRate: 0.5, Elapsed: time.Since(start)}, nil
}
