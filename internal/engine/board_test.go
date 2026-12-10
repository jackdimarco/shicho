package engine_test

import (
	"errors"
	"testing"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

func mustPlay(t *testing.T, b *engine.Board, row, col int) engine.MoveResult {
	t.Helper()
	res, err := b.Play(engine.PointAt(b.Size(), row, col))
	if err != nil {
		t.Fatalf("Play(%d,%d) failed: %v", row, col, err)
	}
	return res
}

func mustPass(t *testing.T, b *engine.Board) engine.MoveResult {
	t.Helper()
	res, err := b.Pass()
	if err != nil {
		t.Fatalf("Pass() failed: %v", err)
	}
	return res
}

// Independent brute-force BFS oracle verifying every chain, liberty bitset,
// stone count, and legality invariant against the incremental bitset-chain engine.
func assertBoardInvariants(t testing.TB, b *engine.Board) {
	t.Helper()

	size := b.Size()
	n := size * size
	var visited [engine.MaxPoints]bool
	seenHeads := make(map[engine.Point]bool)
	stonesCounted := 0

	for p := range engine.Point(n) {
		color := b.At(p)
		if color == engine.Empty {
			if b.ChainHead(p) != engine.NoPoint || b.ChainSize(p) != 0 || b.LibertyCount(p) != 0 {
				t.Fatalf("empty point %d has non-zero chain metadata", p)
			}
			continue
		}
		stonesCounted++
		if visited[p] {
			continue
		}

		queue := []engine.Point{p}
		visited[p] = true
		var group []engine.Point
		var expectedLibs engine.LibertySet

		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			group = append(group, cur)

			nbs, nbCount := b.Neighbors(cur)
			for i := range nbCount {
				nb := nbs[i]
				nbColor := b.At(nb)
				if nbColor == engine.Empty {
					expectedLibs.Set(nb)
				} else if nbColor == color && !visited[nb] {
					visited[nb] = true
					queue = append(queue, nb)
				}
			}
		}

		if expectedLibs.IsEmpty() {
			t.Fatalf("dead chain with 0 liberties remained on board at point %d", p)
		}

		head := b.ChainHead(p)
		if seenHeads[head] {
			t.Fatalf("two distinct chains share chainHead %d", head)
		}
		seenHeads[head] = true

		for _, member := range group {
			if b.ChainHead(member) != head {
				t.Fatalf("member %d has chainHead %d, want %d", member, b.ChainHead(member), head)
			}
			if b.ChainSize(member) != len(group) {
				t.Fatalf("member %d has chainSize %d, want %d", member, b.ChainSize(member), len(group))
			}
			if b.ChainLiberties(member) != expectedLibs {
				t.Fatalf("member %d libs = %v, BFS oracle = %v", member, b.ChainLiberties(member), expectedLibs)
			}
			if b.LibertyCount(member) != expectedLibs.Count() {
				t.Fatalf("member %d libCount = %d, BFS oracle = %d", member, b.LibertyCount(member), expectedLibs.Count())
			}
		}
	}

	if stonesCounted != b.StonesOnBoard() {
		t.Fatalf("stonesOnBoard = %d, counted = %d", b.StonesOnBoard(), stonesCounted)
	}

	for p := range engine.Point(n) {
		legalErr := b.IsLegal(p)
		clone := *b
		_, playErr := clone.Play(p)
		if (legalErr == nil) != (playErr == nil) {
			t.Fatalf("point %d: IsLegal=%v disagreed with Play=%v", p, legalErr, playErr)
		}
	}
}

func TestSingleStoneCaptureAndWin(t *testing.T) {
	t.Parallel()

	b, err := engine.NewBoard(5, 1, protocol.OpeningEmpty)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}

	mustPlay(t, &b, 0, 1)
	mustPlay(t, &b, 0, 0)
	res := mustPlay(t, &b, 1, 0)

	if res.Captured != 1 {
		t.Fatalf("captured = %d, want 1", res.Captured)
	}
	if res.Status != engine.StatusFinished || res.Winner != engine.Black || res.EndReason != engine.EndReasonCaptureTarget {
		t.Fatalf("unexpected result: %+v", res)
	}
	if b.At(engine.PointAt(5, 0, 0)) != engine.Empty {
		t.Fatalf("captured corner stone still present")
	}
	if _, err := b.Play(engine.PointAt(5, 2, 2)); !errors.Is(err, engine.ErrGameOver) {
		t.Fatalf("expected ErrGameOver after finish, got %v", err)
	}
}

func TestMultiGroupSimultaneousCapture(t *testing.T) {
	t.Parallel()

	b, err := engine.NewBoard(5, 10, protocol.OpeningEmpty)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}

	mustPlay(t, &b, 0, 2)
	mustPlay(t, &b, 0, 1)
	mustPlay(t, &b, 1, 1)
	mustPlay(t, &b, 1, 0)
	mustPlay(t, &b, 2, 0)
	mustPass(t, &b)

	res := mustPlay(t, &b, 0, 0)
	if res.Captured != 2 {
		t.Fatalf("captured = %d, want 2", res.Captured)
	}
	if b.Captures(engine.Black) != 2 {
		t.Fatalf("black captures = %d, want 2", b.Captures(engine.Black))
	}
	if b.LibertyCount(engine.PointAt(5, 0, 0)) != 2 {
		t.Fatalf("new corner stone liberties = %d, want 2", b.LibertyCount(engine.PointAt(5, 0, 0)))
	}
	assertBoardInvariants(t, &b)
}

func TestSuicideSingleAndChainRejected(t *testing.T) {
	t.Parallel()

	b, err := engine.NewBoard(5, 10, protocol.OpeningEmpty)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}

	mustPlay(t, &b, 4, 4)
	mustPlay(t, &b, 0, 1)
	mustPlay(t, &b, 4, 3)
	mustPlay(t, &b, 1, 0)

	if err := b.IsLegal(engine.PointAt(5, 0, 0)); !errors.Is(err, engine.ErrSuicide) {
		t.Fatalf("single-stone suicide: got %v, want ErrSuicide", err)
	}
	if _, err := b.Play(engine.PointAt(5, 0, 0)); !errors.Is(err, engine.ErrSuicide) {
		t.Fatalf("Play single-stone suicide: got %v, want ErrSuicide", err)
	}

	mustPlay(t, &b, 3, 0)
	mustPlay(t, &b, 2, 0)
	mustPlay(t, &b, 4, 1)
	mustPlay(t, &b, 3, 1)
	mustPlay(t, &b, 2, 4)
	mustPlay(t, &b, 4, 2)

	if err := b.IsLegal(engine.PointAt(5, 4, 0)); !errors.Is(err, engine.ErrSuicide) {
		t.Fatalf("multi-stone suicide: got %v, want ErrSuicide", err)
	}
	assertBoardInvariants(t, &b)
}

func TestSimpleKoRuleAndClearing(t *testing.T) {
	t.Parallel()

	b, err := engine.NewBoard(5, 10, protocol.OpeningEmpty)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}

	mustPlay(t, &b, 0, 1)
	mustPlay(t, &b, 0, 2)
	mustPlay(t, &b, 1, 0)
	mustPlay(t, &b, 1, 1)
	mustPlay(t, &b, 2, 1)
	mustPlay(t, &b, 2, 2)
	mustPlay(t, &b, 4, 4)
	mustPlay(t, &b, 1, 3)

	res := mustPlay(t, &b, 1, 2)
	if res.Captured != 1 {
		t.Fatalf("captured = %d, want 1", res.Captured)
	}
	koPt := engine.PointAt(5, 1, 1)
	if b.KoPoint() != koPt {
		t.Fatalf("koPoint = %d, want %d", b.KoPoint(), koPt)
	}

	if _, err := b.Play(koPt); !errors.Is(err, engine.ErrKo) {
		t.Fatalf("immediate Ko recapture: got %v, want ErrKo", err)
	}

	mustPlay(t, &b, 4, 0)
	if b.KoPoint() != engine.NoPoint {
		t.Fatalf("koPoint did not clear after another move")
	}
	mustPlay(t, &b, 4, 1)
	recap := mustPlay(t, &b, 1, 1)
	if recap.Captured != 1 {
		t.Fatalf("delayed recapture = %d, want 1", recap.Captured)
	}
	if b.KoPoint() != engine.PointAt(5, 1, 2) {
		t.Fatalf("koPoint after recapture = %d, want %d", b.KoPoint(), engine.PointAt(5, 1, 2))
	}

	mustPass(t, &b)
	if b.KoPoint() != engine.NoPoint {
		t.Fatalf("koPoint did not clear after pass")
	}
	assertBoardInvariants(t, &b)
}

func TestSnapbackIsNotKo(t *testing.T) {
	t.Parallel()

	b, err := engine.NewBoard(5, 10, protocol.OpeningEmpty)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}

	mustPlay(t, &b, 0, 1)
	mustPlay(t, &b, 1, 0)
	mustPlay(t, &b, 1, 2)
	mustPlay(t, &b, 1, 1)
	mustPlay(t, &b, 2, 0)
	mustPlay(t, &b, 0, 2)
	mustPlay(t, &b, 2, 1)

	cap1 := mustPlay(t, &b, 0, 0)
	if cap1.Captured != 1 {
		t.Fatalf("white throw-in capture = %d, want 1", cap1.Captured)
	}
	if b.KoPoint() != engine.NoPoint {
		t.Fatalf("snapback should not set koPoint, got %d", b.KoPoint())
	}

	snap := mustPlay(t, &b, 0, 1)
	if snap.Captured != 3 {
		t.Fatalf("snapback capture = %d, want 3", snap.Captured)
	}
	assertBoardInvariants(t, &b)
}

func TestCrossCutOpeningAcrossAllSizes(t *testing.T) {
	t.Parallel()

	for _, size := range protocol.ValidBoardSizes {
		b, err := engine.NewBoard(size, 5, protocol.OpeningCrossCut)
		if err != nil {
			t.Fatalf("NewBoard(%d, crosscut): %v", size, err)
		}
		if b.Turn() != engine.Black {
			t.Errorf("size %d: turn = %v, want black", size, b.Turn())
		}
		if b.StonesOnBoard() != 4 {
			t.Errorf("size %d: stones = %d, want 4", size, b.StonesOnBoard())
		}
		center := size / 2
		pts := []struct {
			r, c  int
			stone engine.Stone
		}{
			{center - 1, center - 1, engine.Black},
			{center - 1, center, engine.White},
			{center, center - 1, engine.White},
			{center, center, engine.Black},
		}
		for _, tc := range pts {
			p := engine.PointAt(size, tc.r, tc.c)
			if b.At(p) != tc.stone {
				t.Errorf("size %d (%d,%d): got %v, want %v", size, tc.r, tc.c, b.At(p), tc.stone)
			}
			if b.LibertyCount(p) != 2 {
				t.Errorf("size %d (%d,%d): libs = %d, want 2", size, tc.r, tc.c, b.LibertyCount(p))
			}
		}
		assertBoardInvariants(t, &b)
	}
}

func TestDoublePassAndDrawResolution(t *testing.T) {
	t.Parallel()

	b, err := engine.NewBoard(5, 5, protocol.OpeningEmpty)
	if err != nil {
		t.Fatalf("NewBoard: %v", err)
	}
	mustPass(t, &b)
	mustPlay(t, &b, 2, 2)
	if b.ConsecutivePasses() != 0 {
		t.Fatalf("consecutive passes did not reset after move")
	}
	mustPass(t, &b)
	res := mustPass(t, &b)
	if res.Status != engine.StatusFinished || res.Winner != engine.Empty || res.EndReason != engine.EndReasonDraw {
		t.Fatalf("0-0 double pass: got %+v, want draw", res)
	}

	b2, _ := engine.NewBoard(5, 5, protocol.OpeningEmpty)
	mustPlay(t, &b2, 0, 1)
	mustPlay(t, &b2, 0, 0)
	mustPlay(t, &b2, 1, 0)
	mustPass(t, &b2)
	res2 := mustPass(t, &b2)
	if res2.Status != engine.StatusFinished || res2.Winner != engine.Black || res2.EndReason != engine.EndReasonDoublePass {
		t.Fatalf("1-0 double pass: got %+v, want black win", res2)
	}
}

func TestCoordsAndHoshi(t *testing.T) {
	t.Parallel()

	for _, size := range protocol.ValidBoardSizes {
		for p := range engine.Point(size * size) {
			label := engine.FormatCoord(size, p)
			parsed, err := engine.ParseCoord(size, label)
			if err != nil || parsed != p {
				t.Fatalf("size %d point %d: label=%q parsed=%d err=%v", size, p, label, parsed, err)
			}
		}
		if got := len(engine.HoshiPoints(size)); got == 0 {
			t.Fatalf("size %d has no hoshi points", size)
		}
	}

	if p, err := engine.ParseCoord(9, "pass"); err != nil || p != engine.PassPoint {
		t.Fatalf("ParseCoord(pass) = %d, %v", p, err)
	}
	if _, err := engine.ParseCoord(9, "I5"); err == nil {
		t.Fatalf("expected error for skipped column I")
	}
}

func TestBoardValueCopyIsolation(t *testing.T) {
	t.Parallel()

	orig, _ := engine.NewBoard(7, 5, protocol.OpeningCrossCut)
	origHash := orig.Zobrist()
	clone := orig

	if _, err := clone.Play(engine.PointAt(7, 0, 0)); err != nil {
		t.Fatalf("clone.Play: %v", err)
	}
	if orig.At(engine.PointAt(7, 0, 0)) != engine.Empty || orig.Zobrist() != origHash {
		t.Fatalf("mutating value-copied board affected original")
	}
}
