package engine

import (
	"errors"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/jackdimarco/shicho/internal/protocol"
)

const (
	MaxBoardSize = 13
	MaxPoints    = MaxBoardSize * MaxBoardSize
)

type Point uint8

const (
	NoPoint   Point = 255
	PassPoint Point = 255
)

type Stone uint8

const (
	Empty Stone = 0
	Black Stone = 1
	White Stone = 2
)

func (s Stone) Opponent() Stone {
	switch s {
	case Black:
		return White
	case White:
		return Black
	default:
		return Empty
	}
}

func (s Stone) ProtocolColor() protocol.Color {
	switch s {
	case Black:
		return protocol.ColorBlack
	case White:
		return protocol.ColorWhite
	default:
		return ""
	}
}

func StoneFromColor(c protocol.Color) Stone {
	switch c {
	case protocol.ColorBlack:
		return Black
	case protocol.ColorWhite:
		return White
	default:
		return Empty
	}
}

func (s Stone) String() string {
	switch s {
	case Black:
		return "black"
	case White:
		return "white"
	default:
		return "empty"
	}
}

// 192 bits cover every intersection on up to a 13x13 board (169 points).
type LibertySet [3]uint64

func (l *LibertySet) Set(p Point) {
	l[p>>6] |= uint64(1) << (p & 63)
}

func (l *LibertySet) Clear(p Point) {
	l[p>>6] &^= uint64(1) << (p & 63)
}

func (l LibertySet) Has(p Point) bool {
	return (l[p>>6] & (uint64(1) << (p & 63))) != 0
}

func (l LibertySet) Or(other LibertySet) LibertySet {
	return LibertySet{
		l[0] | other[0],
		l[1] | other[1],
		l[2] | other[2],
	}
}

func (l LibertySet) IsEmpty() bool {
	return (l[0] | l[1] | l[2]) == 0
}

func (l LibertySet) Count() int {
	return bits.OnesCount64(l[0]) + bits.OnesCount64(l[1]) + bits.OnesCount64(l[2])
}

func (l LibertySet) First() Point {
	if l[0] != 0 {
		return Point(bits.TrailingZeros64(l[0]))
	}
	if l[1] != 0 {
		return Point(64 + bits.TrailingZeros64(l[1]))
	}
	if l[2] != 0 {
		return Point(128 + bits.TrailingZeros64(l[2]))
	}
	return NoPoint
}

func (l *LibertySet) PopFirst() (Point, bool) {
	for i := range l {
		if l[i] != 0 {
			tz := bits.TrailingZeros64(l[i])
			l[i] &= l[i] - 1
			return Point(i*64 + tz), true
		}
	}
	return NoPoint, false
}

func (l LibertySet) AppendPoints(dst []Point) []Point {
	for i, word := range l {
		for word != 0 {
			tz := bits.TrailingZeros64(word)
			dst = append(dst, Point(i*64+tz))
			word &= word - 1
		}
	}
	return dst
}

type MatchStatus string

const (
	StatusPlaying  MatchStatus = "playing"
	StatusFinished MatchStatus = "finished"
)

type EndReason string

const (
	EndReasonNone          EndReason = ""
	EndReasonCaptureTarget EndReason = "capture_target"
	EndReasonDoublePass    EndReason = "double_pass"
	EndReasonDraw          EndReason = "draw"
	EndReasonResign        EndReason = "resign"
	EndReasonTimeout       EndReason = "timeout"
	EndReasonAbandon       EndReason = "abandon"
)

type MoveResult struct {
	Captured  uint8
	Status    MatchStatus
	Winner    Stone
	EndReason EndReason
}

var (
	ErrGameOver    = errors.New("game is already finished")
	ErrOutOfBounds = errors.New("point is out of bounds")
	ErrOccupied    = errors.New("intersection is already occupied")
	ErrKo            = errors.New("move violates simple ko rule")
	ErrSuicide       = errors.New("suicide move is illegal")
	ErrInvalidPlayer = errors.New("player must be black or white")
)

func PointAt(size, row, col int) Point {
	return Point(row*size + col)
}

func RowCol(size int, p Point) (row, col int) {
	return int(p) / size, int(p) % size
}

// Go column labels skip 'I' by convention to avoid ambiguity with '1'.
const goColumns = "ABCDEFGHJKLMN"

func FormatCoord(size int, p Point) string {
	if p == PassPoint {
		return "PASS"
	}
	row, col := RowCol(size, p)
	return fmt.Sprintf("%c%d", goColumns[col], size-row)
}

func ParseCoord(size int, raw string) (Point, error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if s == "PASS" {
		return PassPoint, nil
	}
	if len(s) < 2 || len(s) > 3 {
		return NoPoint, fmt.Errorf("invalid coordinate %q", raw)
	}
	col := strings.IndexByte(goColumns[:size], s[0])
	if col < 0 {
		return NoPoint, fmt.Errorf("invalid column in %q", raw)
	}
	rank, err := strconv.Atoi(s[1:])
	if err != nil || rank < 1 || rank > size {
		return NoPoint, fmt.Errorf("invalid rank in %q", raw)
	}
	row := size - rank
	return PointAt(size, row, col), nil
}

func HoshiPoints(size int) []Point {
	switch size {
	case 5:
		return []Point{PointAt(5, 2, 2)}
	case 7:
		return []Point{
			PointAt(7, 2, 2), PointAt(7, 2, 4),
			PointAt(7, 3, 3),
			PointAt(7, 4, 2), PointAt(7, 4, 4),
		}
	case 9:
		return []Point{
			PointAt(9, 2, 2), PointAt(9, 2, 6),
			PointAt(9, 4, 4),
			PointAt(9, 6, 2), PointAt(9, 6, 6),
		}
	case 13:
		return []Point{
			PointAt(13, 3, 3), PointAt(13, 3, 9),
			PointAt(13, 6, 6),
			PointAt(13, 9, 3), PointAt(13, 9, 9),
		}
	default:
		return nil
	}
}
