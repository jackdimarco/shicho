package engine

import "github.com/jackdimarco/shicho/internal/protocol"

type Board struct {
	size              uint8
	pointCount        uint8
	captureTarget     uint16
	turn              Stone
	koPoint           Point
	consecutivePasses uint8
	finished          bool
	winner            Stone
	endReason         EndReason
	captures          [3]uint16
	stonesOnBoard     uint16
	zobrist           uint64

	cells     [MaxPoints]Stone
	chainHead [MaxPoints]Point
	chainNext [MaxPoints]Point
	chainSize [MaxPoints]uint8
	chainLibs [MaxPoints]LibertySet
}

func NewBoard(size, captureTarget int, opening protocol.Opening) (Board, error) {
	cfg := protocol.GameConfig{
		BoardSize:     size,
		CaptureTarget: captureTarget,
		Opening:       opening,
		TimeControl:   protocol.TimeControl{Kind: protocol.TimeControlUnlimited},
		HostColor:     protocol.HostColorBlack,
	}
	if err := protocol.ValidateGameConfig(cfg); err != nil {
		return Board{}, err
	}

	b := Board{
		size:          uint8(size),
		pointCount:    uint8(size * size),
		captureTarget: uint16(captureTarget),
		turn:          Black,
		koPoint:       NoPoint,
	}

	if opening == protocol.OpeningCrossCut {
		center := size / 2
		crossCut := [4]Point{
			PointAt(size, center-1, center-1),
			PointAt(size, center-1, center),
			PointAt(size, center, center),
			PointAt(size, center, center-1),
		}
		for _, p := range crossCut {
			if _, err := b.Play(p); err != nil {
				return Board{}, err
			}
		}
	}

	return b, nil
}

func (b *Board) Size() int              { return int(b.size) }
func (b *Board) PointCount() int        { return int(b.pointCount) }
func (b *Board) CaptureTarget() int     { return int(b.captureTarget) }
func (b *Board) Turn() Stone            { return b.turn }
func (b *Board) KoPoint() Point         { return b.koPoint }
func (b *Board) ConsecutivePasses() int { return int(b.consecutivePasses) }
func (b *Board) Finished() bool         { return b.finished }
func (b *Board) Winner() Stone          { return b.winner }
func (b *Board) EndReason() EndReason   { return b.endReason }
func (b *Board) Captures(s Stone) int   { return int(b.captures[s]) }
func (b *Board) StonesOnBoard() int     { return int(b.stonesOnBoard) }
func (b *Board) Zobrist() uint64        { return b.zobrist }

func (b *Board) Status() MatchStatus {
	if b.finished {
		return StatusFinished
	}
	return StatusPlaying
}

func (b *Board) At(p Point) Stone {
	if int(p) >= int(b.pointCount) {
		return Empty
	}
	return b.cells[p]
}

func (b *Board) ChainHead(p Point) Point {
	if int(p) >= int(b.pointCount) || b.cells[p] == Empty {
		return NoPoint
	}
	return b.chainHead[p]
}

func (b *Board) ChainSize(p Point) int {
	if int(p) >= int(b.pointCount) || b.cells[p] == Empty {
		return 0
	}
	return int(b.chainSize[b.chainHead[p]])
}

func (b *Board) ChainLiberties(p Point) LibertySet {
	if int(p) >= int(b.pointCount) || b.cells[p] == Empty {
		return LibertySet{}
	}
	return b.chainLibs[b.chainHead[p]]
}

func (b *Board) LibertyCount(p Point) int {
	if int(p) >= int(b.pointCount) || b.cells[p] == Empty {
		return 0
	}
	return b.chainLibs[b.chainHead[p]].Count()
}

func (b *Board) Neighbors(p Point) ([4]Point, int) {
	nl := neighborsFor(b.size)[p]
	return nl.pts, int(nl.count)
}

func (b *Board) IsLegal(p Point) error {
	if b.finished {
		return ErrGameOver
	}
	if p == PassPoint {
		return nil
	}
	if int(p) >= int(b.pointCount) {
		return ErrOutOfBounds
	}
	if b.cells[p] != Empty {
		return ErrOccupied
	}
	if p == b.koPoint {
		return ErrKo
	}

	mover := b.turn
	opp := mover.Opponent()
	nl := &neighborsFor(b.size)[p]

	for i := range nl.count {
		nb := nl.pts[i]
		c := b.cells[nb]
		if c == Empty {
			return nil
		}
		head := b.chainHead[nb]
		if c == opp {
			if b.chainLibs[head].Count() == 1 {
				return nil
			}
		} else {
			if b.chainLibs[head].Count() > 1 {
				return nil
			}
		}
	}

	return ErrSuicide
}

func (b *Board) LegalMoves(dst []Point) []Point {
	if b.finished {
		return dst
	}
	for p := range Point(b.pointCount) {
		if b.IsLegal(p) == nil {
			dst = append(dst, p)
		}
	}
	return dst
}

func (b *Board) Play(p Point) (MoveResult, error) {
	res, _, err := b.playInternal(p, nil, false)
	return res, err
}

func (b *Board) PlayCaptureList(p Point, capturedDst []Point) (MoveResult, []Point, error) {
	return b.playInternal(p, capturedDst, true)
}

func (b *Board) Pass() (MoveResult, error) {
	return b.Play(PassPoint)
}

func (b *Board) playInternal(p Point, capturedDst []Point, recordCaptured bool) (MoveResult, []Point, error) {
	if err := b.IsLegal(p); err != nil {
		return MoveResult{}, capturedDst, err
	}

	mover := b.turn
	opp := mover.Opponent()

	if b.koPoint != NoPoint {
		b.zobrist ^= zobristKo[b.koPoint]
		b.koPoint = NoPoint
	}

	if p == PassPoint {
		b.consecutivePasses++
		b.turn = opp
		b.zobrist ^= zobristTurn

		if b.consecutivePasses >= 2 {
			b.finished = true
			switch {
			case b.captures[Black] > b.captures[White]:
				b.winner = Black
				b.endReason = EndReasonDoublePass
			case b.captures[White] > b.captures[Black]:
				b.winner = White
				b.endReason = EndReasonDoublePass
			default:
				b.winner = Empty
				b.endReason = EndReasonDraw
			}
		}

		return MoveResult{
			Status:    b.Status(),
			Winner:    b.winner,
			EndReason: b.endReason,
		}, capturedDst, nil
	}

	b.consecutivePasses = 0
	b.cells[p] = mover
	b.stonesOnBoard++
	b.zobrist ^= zobristStone[mover][p]

	b.chainHead[p] = p
	b.chainNext[p] = p
	b.chainSize[p] = 1
	b.chainLibs[p] = LibertySet{}

	nbs := neighborsFor(b.size)
	nl := &nbs[p]

	for i := range nl.count {
		nb := nl.pts[i]
		if b.cells[nb] == Empty {
			b.chainLibs[p].Set(nb)
		} else {
			b.chainLibs[b.chainHead[nb]].Clear(p)
		}
	}

	var totalCaptured uint8
	singleCapturedPt := NoPoint

	for i := range nl.count {
		nb := nl.pts[i]
		if b.cells[nb] != opp {
			continue
		}
		head := b.chainHead[nb]
		if !b.chainLibs[head].IsEmpty() {
			continue
		}
		var n uint8
		n, singleCapturedPt, capturedDst = b.removeChain(head, mover, nbs, capturedDst, recordCaptured)
		totalCaptured += n
	}

	for i := range nl.count {
		nb := nl.pts[i]
		if b.cells[nb] != mover {
			continue
		}
		h1 := b.chainHead[p]
		h2 := b.chainHead[nb]
		if h1 != h2 {
			b.mergeChains(h1, h2)
		}
	}

	if totalCaptured > 0 {
		b.captures[mover] += uint16(totalCaptured)
		// Simple Ko only triggers when a 1-stone capture leaves the placed stone alone in atari.
		if totalCaptured == 1 {
			pHead := b.chainHead[p]
			if b.chainSize[pHead] == 1 && b.chainLibs[pHead].Count() == 1 {
				b.koPoint = singleCapturedPt
				b.zobrist ^= zobristKo[b.koPoint]
			}
		}
	}

	if b.captures[mover] >= b.captureTarget {
		b.finished = true
		b.winner = mover
		b.endReason = EndReasonCaptureTarget
	}

	b.turn = opp
	b.zobrist ^= zobristTurn

	return MoveResult{
		Captured:  totalCaptured,
		Status:    b.Status(),
		Winner:    b.winner,
		EndReason: b.endReason,
	}, capturedDst, nil
}

func (b *Board) removeChain(
	head Point,
	capturer Stone,
	nbs *[MaxPoints]neighborList,
	capturedDst []Point,
	recordCaptured bool,
) (uint8, Point, []Point) {
	opp := capturer.Opponent()
	var count uint8
	lastPt := NoPoint

	cur := head
	for {
		next := b.chainNext[cur]
		b.cells[cur] = Empty
		b.stonesOnBoard--
		b.zobrist ^= zobristStone[opp][cur]
		b.chainHead[cur] = 0
		b.chainNext[cur] = 0
		if recordCaptured {
			capturedDst = append(capturedDst, cur)
		}
		count++
		lastPt = cur

		cnl := &nbs[cur]
		for i := range cnl.count {
			adj := cnl.pts[i]
			if b.cells[adj] == capturer {
				b.chainLibs[b.chainHead[adj]].Set(cur)
			}
		}

		if next == head {
			break
		}
		cur = next
	}

	b.chainSize[head] = 0
	b.chainLibs[head] = LibertySet{}
	return count, lastPt, capturedDst
}

func (b *Board) mergeChains(h1, h2 Point) {
	dst, src := h1, h2
	if b.chainSize[dst] < b.chainSize[src] {
		dst, src = src, dst
	}

	cur := src
	for {
		b.chainHead[cur] = dst
		cur = b.chainNext[cur]
		if cur == src {
			break
		}
	}

	// Swapping outgoing links of two disjoint circular lists merges them into one cycle.
	b.chainNext[dst], b.chainNext[src] = b.chainNext[src], b.chainNext[dst]
	b.chainSize[dst] += b.chainSize[src]
	b.chainLibs[dst] = b.chainLibs[dst].Or(b.chainLibs[src])
	b.chainSize[src] = 0
	b.chainLibs[src] = LibertySet{}
}
