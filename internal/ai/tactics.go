package ai

import "github.com/jackdimarco/shicho/internal/engine"

func moveCaptureGain(b *engine.Board, p engine.Point) int {
	if p == engine.PassPoint || b.At(p) != engine.Empty {
		return 0
	}
	opp := b.Turn().Opponent()
	nbs, count := b.Neighbors(p)

	var seen [4]engine.Point
	seenCount := 0
	gain := 0

	for i := range count {
		nb := nbs[i]
		if b.At(nb) != opp {
			continue
		}
		if b.LibertyCount(nb) != 1 {
			continue
		}
		head := b.ChainHead(nb)
		dup := false
		for j := range seenCount {
			if seen[j] == head {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		seen[seenCount] = head
		seenCount++
		gain += b.ChainSize(head)
	}
	return gain
}

func isSelfAtari(b *engine.Board, p engine.Point) bool {
	if moveCaptureGain(b, p) > 0 {
		return false
	}
	return resultingLibertyCount(b, p) <= 1
}

func findImmediateWin(b *engine.Board, legal []engine.Point) (engine.Point, bool) {
	mover := b.Turn()
	opp := mover.Opponent()
	if b.ConsecutivePasses() == 1 && b.Captures(mover) > b.Captures(opp) {
		return engine.PassPoint, true
	}

	needed := b.CaptureTarget() - b.Captures(mover)
	bestMove := engine.NoPoint
	bestGain := 0
	for _, p := range legal {
		if p == engine.PassPoint {
			continue
		}
		gain := moveCaptureGain(b, p)
		if gain >= needed && gain > bestGain {
			bestGain = gain
			bestMove = p
		}
	}
	return bestMove, bestMove != engine.NoPoint
}

func opponentHasImmediateWin(b *engine.Board) bool {
	if b.Finished() {
		return false
	}
	mover := b.Turn()
	needed := b.CaptureTarget() - b.Captures(mover)
	if needed <= 0 {
		return true
	}
	ptCount := b.PointCount()
	for p := range engine.Point(ptCount) {
		if b.At(p) != engine.Empty || p == b.KoPoint() {
			continue
		}
		if moveCaptureGain(b, p) >= needed {
			return true
		}
	}
	return false
}

func filterThreatDefenses(b *engine.Board, legal []engine.Point, dst []engine.Point) ([]engine.Point, bool) {
	probe := *b
	if _, err := probe.Pass(); err != nil || probe.Finished() {
		return dst, false
	}
	if !opponentHasImmediateWin(&probe) {
		return dst, false
	}

	dst = dst[:0]
	for _, p := range legal {
		if p == engine.PassPoint {
			continue
		}
		next := *b
		if _, err := next.Play(p); err != nil {
			continue
		}
		if next.Finished() && next.Winner() == b.Turn() {
			dst = dst[:0]
			dst = append(dst, p)
			return dst, true
		}
		if !opponentHasImmediateWin(&next) {
			dst = append(dst, p)
		}
	}
	if len(dst) == 0 {
		return dst, false
	}
	return dst, true
}

func computeMovePriors(
	b *engine.Board,
	moves []engine.Point,
	lastMove engine.Point,
	lr *ladderReader,
	useLadder bool,
	dst []float32,
) []float32 {
	dst = dst[:0]
	size := b.Size()
	mover := b.Turn()
	opp := mover.Opponent()
	needed := b.CaptureTarget() - b.Captures(mover)
	oppNeeded := b.CaptureTarget() - b.Captures(opp)
	center := float64(size-1) / 2.0

	lastRow, lastCol := -10, -10
	if lastMove != engine.NoPoint && lastMove != engine.PassPoint {
		lastRow, lastCol = engine.RowCol(size, lastMove)
	}

	var ladderBonus [engine.MaxPoints]float32
	var deadEscape [engine.MaxPoints]bool

	if useLadder && lr != nil {
		var seenOwn [engine.MaxPoints]bool
		var seenOpp [engine.MaxPoints]bool
		ptCount := b.PointCount()

		for p := range engine.Point(ptCount) {
			c := b.At(p)
			if c == engine.Empty {
				continue
			}
			head := b.ChainHead(p)
			if c == mover {
				if seenOwn[head] {
					continue
				}
				seenOwn[head] = true
				if b.LibertyCount(head) == 1 {
					escPt := b.ChainLiberties(head).First()
					if escPt != engine.NoPoint {
						if !lr.CanEscape(b, head) {
							deadEscape[escPt] = true
						}
					}
				}
			} else {
				if seenOpp[head] {
					continue
				}
				seenOpp[head] = true
				if b.LibertyCount(head) == 2 {
					if chasePt, ok := lr.FindChaseMove(b, head); ok {
						bonus := float32(0.28)
						if b.ChainSize(head) >= needed {
							bonus = 0.40
						}
						if bonus > ladderBonus[chasePt] {
							ladderBonus[chasePt] = bonus
						}
					}
				}
			}
		}
	}

	for _, p := range moves {
		if p == engine.PassPoint {
			dst = append(dst, 0.05)
			continue
		}

		score := float32(0.42)
		row, col := engine.RowCol(size, p)

		gain := moveCaptureGain(b, p)
		resLibs := resultingLibertyCount(b, p)

		if gain > 0 {
			if gain >= needed {
				score = 0.96
			} else {
				score += 0.30 + float32(min(gain, 4))*0.04
			}
		}

		nbs, nbCount := b.Neighbors(p)
		adjEnemyTwoLib := 0
		adjOwnAtariSize := 0
		adjOwnTwoLib := 0
		adjAnyStone := false

		var seenHead [4]engine.Point
		seenN := 0

		for i := range nbCount {
			nb := nbs[i]
			c := b.At(nb)
			if c == engine.Empty {
				continue
			}
			adjAnyStone = true
			head := b.ChainHead(nb)
			dup := false
			for j := range seenN {
				if seenHead[j] == head {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			seenHead[seenN] = head
			seenN++

			libs := b.LibertyCount(head)
			sz := b.ChainSize(head)
			if c == mover {
				if libs == 1 {
					adjOwnAtariSize += sz
				} else if libs == 2 {
					adjOwnTwoLib++
				}
			} else {
				if libs == 2 {
					adjEnemyTwoLib += sz
				}
			}
		}

		if adjOwnAtariSize > 0 {
			if deadEscape[p] && gain == 0 {
				score -= 0.24
			} else if resLibs >= 2 || gain > 0 {
				saveBoost := float32(0.24) + float32(min(adjOwnAtariSize, 4))*0.03
				if adjOwnAtariSize >= oppNeeded {
					saveBoost += 0.14
				}
				score += saveBoost
			} else {
				score -= 0.22
			}
		}

		if adjEnemyTwoLib > 0 && (resLibs >= 2 || gain > 0) {
			score += 0.14 + float32(min(adjEnemyTwoLib, 3))*0.02
		}

		if adjOwnTwoLib > 0 && resLibs >= 3 {
			score += 0.06
		}

		if ladderBonus[p] > 0 {
			score += ladderBonus[p]
		}

		if gain == 0 && resLibs <= 1 {
			score -= 0.30
		}

		hasDiag := !adjAnyStone && hasDiagonalStone(b, size, row, col)
		if hasDiag {
			score += 0.06
		}

		if lastRow >= 0 {
			dr := absInt(row - lastRow)
			dc := absInt(col - lastCol)
			dist := max(dr, dc)
			switch dist {
			case 1:
				score += 0.12
			case 2:
				score += 0.06
			default:
				if !adjAnyStone && !hasDiag && b.StonesOnBoard() >= 2 {
					score -= 0.18
				}
			}
		} else if !adjAnyStone && !hasDiag {
			if b.StonesOnBoard() >= 2 {
				score -= 0.18
			} else {
				// On an open board, prefer interior intersections with 4 liberties over edge traps.
				dRow := absFloat(float64(row) - center)
				dCol := absFloat(float64(col) - center)
				norm := (dRow + dCol) / float64(size)
				score += float32(0.12 - norm*0.16)
			}
		}

		if row == 0 || row == size-1 || col == 0 || col == size-1 {
			if !adjAnyStone && gain == 0 {
				score -= 0.14
			}
		}

		if score < 0.04 {
			score = 0.04
		} else if score > 0.96 {
			score = 0.96
		}
		dst = append(dst, score)
	}

	return dst
}

func hasDiagonalStone(b *engine.Board, size, row, col int) bool {
	if row > 0 {
		if col > 0 && b.At(engine.PointAt(size, row-1, col-1)) != engine.Empty {
			return true
		}
		if col+1 < size && b.At(engine.PointAt(size, row-1, col+1)) != engine.Empty {
			return true
		}
	}
	if row+1 < size {
		if col > 0 && b.At(engine.PointAt(size, row+1, col-1)) != engine.Empty {
			return true
		}
		if col+1 < size && b.At(engine.PointAt(size, row+1, col+1)) != engine.Empty {
			return true
		}
	}
	return false
}

func selectHeavyPlayoutMove(b *engine.Board, lastMove engine.Point, rng *fastRNG) engine.Point {
	mover := b.Turn()
	opp := mover.Opponent()
	size := b.Size()

	if b.ConsecutivePasses() == 1 && b.Captures(mover) > b.Captures(opp) {
		return engine.PassPoint
	}

	if lastMove != engine.NoPoint && lastMove != engine.PassPoint {
		var urgent [16]engine.Point
		urgentN := 0

		nbs, nbCount := b.Neighbors(lastMove)

		if b.At(lastMove) == opp && b.LibertyCount(lastMove) == 1 {
			capPt := b.ChainLiberties(lastMove).First()
			if capPt != engine.NoPoint && b.IsLegal(capPt) == nil {
				urgent[urgentN] = capPt
				urgentN++
			}
		}

		for i := range nbCount {
			nb := nbs[i]
			c := b.At(nb)
			if c == engine.Empty {
				continue
			}
			libs := b.LibertyCount(nb)
			if c == mover && libs == 1 {
				esc := b.ChainLiberties(nb).First()
				if esc != engine.NoPoint && b.IsLegal(esc) == nil && !isSelfAtari(b, esc) {
					urgentN = appendUniqueSmall(urgent[:], urgentN, esc)
				}
			} else if c == opp && libs == 1 {
				capPt := b.ChainLiberties(nb).First()
				if capPt != engine.NoPoint && b.IsLegal(capPt) == nil {
					urgentN = appendUniqueSmall(urgent[:], urgentN, capPt)
				}
			}
		}

		if urgentN > 0 && rng.Intn(100) < 88 {
			return urgent[rng.Intn(urgentN)]
		}

		if rng.Intn(100) < 68 {
			var localGood [8]engine.Point
			localGoodN := 0
			var localAtari [8]engine.Point
			localAtariN := 0

			lr, lc := engine.RowCol(size, lastMove)
			for dr := -1; dr <= 1; dr++ {
				r := lr + dr
				if r < 0 || r >= size {
					continue
				}
				for dc := -1; dc <= 1; dc++ {
					if dr == 0 && dc == 0 {
						continue
					}
					c := lc + dc
					if c < 0 || c >= size {
						continue
					}
					pt := engine.PointAt(size, r, c)
					if b.At(pt) != engine.Empty || b.IsLegal(pt) != nil {
						continue
					}
					if isSelfAtari(b, pt) {
						continue
					}
					if putsEnemyInAtari(b, pt, opp) {
						localAtari[localAtariN] = pt
						localAtariN++
					} else {
						localGood[localGoodN] = pt
						localGoodN++
					}
				}
			}

			if localAtariN > 0 {
				return localAtari[rng.Intn(localAtariN)]
			}
			if localGoodN > 0 {
				return localGood[rng.Intn(localGoodN)]
			}
		}
	}

	return selectRandomFallbackMove(b, rng, true)
}

func selectLightPlayoutMove(b *engine.Board, lastMove engine.Point, rng *fastRNG) engine.Point {
	mover := b.Turn()
	opp := mover.Opponent()
	if b.ConsecutivePasses() == 1 && b.Captures(mover) > b.Captures(opp) {
		return engine.PassPoint
	}

	if lastMove != engine.NoPoint && lastMove != engine.PassPoint && rng.Intn(100) < 55 {
		if b.At(lastMove) == opp && b.LibertyCount(lastMove) == 1 {
			capPt := b.ChainLiberties(lastMove).First()
			if capPt != engine.NoPoint && b.IsLegal(capPt) == nil {
				return capPt
			}
		}
	}

	return selectRandomFallbackMove(b, rng, false)
}

func selectRandomFallbackMove(b *engine.Board, rng *fastRNG, avoidSelfAtari bool) engine.Point {
	ptCount := b.PointCount()
	start := rng.Intn(ptCount)
	fallback := engine.NoPoint

	for offset := range ptCount {
		idx := start + offset
		if idx >= ptCount {
			idx -= ptCount
		}
		p := engine.Point(idx)
		if b.At(p) != engine.Empty || b.IsLegal(p) != nil {
			continue
		}
		if !avoidSelfAtari {
			return p
		}
		if !isSelfAtari(b, p) {
			return p
		}
		if fallback == engine.NoPoint {
			fallback = p
		}
	}

	if fallback != engine.NoPoint {
		return fallback
	}
	return engine.PassPoint
}

func putsEnemyInAtari(b *engine.Board, p engine.Point, opp engine.Stone) bool {
	nbs, count := b.Neighbors(p)
	for i := range count {
		nb := nbs[i]
		if b.At(nb) == opp && b.LibertyCount(nb) == 2 {
			return true
		}
	}
	return false
}

func appendUniqueSmall(buf []engine.Point, n int, p engine.Point) int {
	if n >= len(buf) {
		return n
	}
	for i := range n {
		if buf[i] == p {
			return n
		}
	}
	buf[n] = p
	return n + 1
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func absFloat(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
