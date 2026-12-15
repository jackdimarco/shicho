package room

import (
	"errors"
	"time"

	"github.com/jackdimarco/shicho/internal/protocol"
)

var (
	ErrRoomNotFound      = errors.New("room not found")
	ErrRoomFull          = errors.New("room is full")
	ErrRoomExpired       = errors.New("room has expired")
	ErrInvalidToken      = errors.New("invalid seat token")
	ErrNotYourTurn       = errors.New("not your turn")
	ErrRoomNotPlaying    = errors.New("room is not in active play")
	ErrRoomNotFinished   = errors.New("match is not finished")
	ErrRematchNotAllowed = errors.New("rematch requires both seats occupied")
	ErrServerFull        = errors.New("server room capacity reached")
)

const (
	DefaultIdleTTL        = 10 * time.Minute
	DefaultPlayingIdleTTL = 30 * time.Minute
	DefaultFinishedTTL    = 5 * time.Minute
	DefaultGracePeriod    = 60 * time.Second
	DefaultTickInterval   = 250 * time.Millisecond
	DefaultMaxRooms       = 500
)

type MatchSummary struct {
	RoomCode    string
	MatchNumber int
	Config      protocol.GameConfig
	Black       protocol.PlayerRef
	White       protocol.PlayerRef
	Winner      protocol.Color
	EndReason   protocol.EndReason
	Captures    protocol.CaptureScore
	MoveCount   int
	FinishedAt  time.Time
}

type Options struct {
	IdleTTL         time.Duration
	PlayingIdleTTL  time.Duration
	FinishedTTL     time.Duration
	GracePeriod     time.Duration
	TickInterval    time.Duration
	MaxRooms        int
	Now             func() time.Time
	RandBytes       func([]byte) error
	OnMatchFinished func(MatchSummary)
}

func (o Options) withDefaults() Options {
	if o.IdleTTL <= 0 {
		o.IdleTTL = DefaultIdleTTL
	}
	if o.PlayingIdleTTL <= 0 {
		o.PlayingIdleTTL = DefaultPlayingIdleTTL
	}
	if o.FinishedTTL <= 0 {
		o.FinishedTTL = DefaultFinishedTTL
	}
	if o.GracePeriod <= 0 {
		o.GracePeriod = DefaultGracePeriod
	}
	if o.TickInterval <= 0 {
		o.TickInterval = DefaultTickInterval
	}
	if o.MaxRooms <= 0 {
		o.MaxRooms = DefaultMaxRooms
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return o
}

type JoinResult struct {
	Code      string
	SeatToken string
	Color     protocol.Color
}

type Attachment struct {
	ConnID   uint64
	Color    protocol.Color
	Outbound <-chan protocol.WSServerMessage
}
