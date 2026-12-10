package ai

import "github.com/jackdimarco/shicho/internal/engine"

const (
	maxLadderDepth = 32
	maxLadderNodes = 64
)

// Fixed scratch stack avoids recursive stack growth and heap allocation during search.
type ladderReader struct {
	stack [maxLadderDepth + 2]engine.Board
	nodes int
}

func (lr *ladderReader) CanEscape(b *engine.Board, target engine.Point) bool {
	defender := b.At(target)
	if defender == engine.Empty || b.Turn() != defender {
		return false
	}
	if b.LibertyCount(target) != 1 {
		return b.LibertyCount(target) >= 2
	}
	lr.nodes = 0
	return lr.escape(b, target, engine.NoPoint, 0)
}

func (lr *ladderReader) FindChaseMove(b *engine.Board, target engine.Point) (engine.Point, bool) {
	defender := b.At(target)
	if defender == engine.Empty || b.Turn() != defender.Opponent() {
		return engine.NoPoint, false
	}
	if b.LibertyCount(target) != 2 {
		return engine.NoPoint, false
	}
	lr.nodes = 0
	return lr.chase(b, target, 0)
}

func (lr *ladderReader) escape(b *engine.Board, target, lastAttacker engine.Point, depth int) bool {
	if depth >= maxLadderDepth || lr.nodes >= maxLadderNodes {
		return true
	}
	lr.nodes++

	defender := b.At(target)
	attacker := defender.Opponent()

	if lastAttacker != engine.NoPoint && b.At(lastAttacker) == attacker && b.LibertyCount(lastAttacker) == 1 {
		capPt := b.ChainLiberties(lastAttacker).First()
		if capPt != engine.NoPoint && lr.tryEscapeMove(b, target, capPt, defender, depth) {
			return true
		}
	}

	libs := b.ChainLiberties(target)
	escPt := libs.First()
	if escPt == engine.NoPoint {
		return false
	}

	if lr.tryEscapeMove(b, target, escPt, defender, depth) {
		return true
	}

	nbs, count := b.Neighbors(escPt)
	for i := range count {
		nb := nbs[i]
		if b.At(nb) == attacker && b.LibertyCount(nb) == 1 {
			capPt := b.ChainLiberties(nb).First()
			if capPt != engine.NoPoint && capPt != escPt && capPt != lastAttacker {
				if lr.tryEscapeMove(b, target, capPt, defender, depth) {
					return true
				}
			}
		}
	}

	return false
}

func (lr *ladderReader) tryEscapeMove(b *engine.Board, target, move engine.Point, defender engine.Stone, depth int) bool {
	next := &lr.stack[depth]
	*next = *b
	if _, err := next.Play(move); err != nil {
		return false
	}
	if next.Finished() {
		return next.Winner() == defender
	}
	if next.At(target) != defender {
		return false
	}
	newLibs := next.LibertyCount(target)
	if newLibs >= 3 {
		return true
	}
	if newLibs <= 1 {
		return false
	}
	_, captured := lr.chase(next, target, depth+1)
	return !captured
}

func (lr *ladderReader) chase(b *engine.Board, target engine.Point, depth int) (engine.Point, bool) {
	if depth >= maxLadderDepth || lr.nodes >= maxLadderNodes {
		return engine.NoPoint, false
	}
	lr.nodes++

	defender := b.At(target)
	attacker := defender.Opponent()
	libs := b.ChainLiberties(target)

	l1, ok1 := libs.PopFirst()
	l2, ok2 := libs.PopFirst()
	if !ok1 || !ok2 {
		return engine.NoPoint, false
	}

	// Order the outside atari (more resulting liberties for attacker) first to prune fast.
	cands := [2]engine.Point{l1, l2}
	if resultingLibertyCount(b, l2) > resultingLibertyCount(b, l1) {
		cands[0], cands[1] = l2, l1
	}

	for _, cand := range cands {
		next := &lr.stack[depth]
		*next = *b
		if _, err := next.Play(cand); err != nil {
			continue
		}
		if next.Finished() {
			if next.Winner() == attacker {
				return cand, true
			}
			continue
		}
		if next.At(target) != defender {
			return cand, true
		}
		if next.LibertyCount(target) != 1 {
			continue
		}
		if !lr.escape(next, target, cand, depth+1) {
			return cand, true
		}
	}

	return engine.NoPoint, false
}

func resultingLibertyCount(b *engine.Board, p engine.Point) int {
	if p == engine.PassPoint || b.At(p) != engine.Empty {
		return 0
	}
	mover := b.Turn()
	nbs, count := b.Neighbors(p)
	var libs engine.LibertySet

	for i := range count {
		nb := nbs[i]
		c := b.At(nb)
		if c == engine.Empty {
			libs.Set(nb)
		} else if c == mover {
			libs = libs.Or(b.ChainLiberties(nb))
		}
	}
	libs.Clear(p)
	return libs.Count()
}
