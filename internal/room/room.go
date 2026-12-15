package room

import (
	"time"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

type seat struct {
	token         string
	color         protocol.Color
	player        protocol.PlayerRef
	connected     bool
	everConnected bool
	rematchReady  bool
	connID        uint64
	outbound      chan protocol.WSServerMessage
}

type eventKind int

const (
	evJoin eventKind = iota
	evAttach
	evDetach
	evPlay
	evPass
	evResign
	evRematch
	evTick
	evClose
)

type roomEvent struct {
	kind       eventKind
	token      string
	player     protocol.PlayerRef
	connID     uint64
	point      int
	replyJoin  chan joinReply
	replyAtt   chan attachReply
	replyErr   chan error
	replyEmpty chan struct{}
}

type joinReply struct {
	res JoinResult
	err error
}

type attachReply struct {
	att Attachment
	err error
}

type Room struct {
	code     string
	opts     Options
	onExpire func(string)
	newToken func() (string, error)

	events chan roomEvent
	done   chan struct{}

	// All fields below are owned exclusively by the actor goroutine in run().
	config           protocol.GameConfig
	game             *engine.Game
	phase            protocol.RoomPhase
	seats            [2]*seat
	matchNumber      int
	nextConnID       uint64
	blackMs          int64
	whiteMs          int64
	activeClock      protocol.Color
	lastClockAt      time.Time
	lastBroadcastAt  time.Time
	lastActivityAt   time.Time
	idleDeadline     time.Time
	finishedDeadline time.Time
	graceDeadline    time.Time
	gracePlayer      protocol.Color
}

func newRoom(
	code string,
	cfg protocol.GameConfig,
	hostColor protocol.Color,
	hostToken string,
	hostPlayer protocol.PlayerRef,
	opts Options,
	newToken func() (string, error),
	onExpire func(string),
) (*Room, error) {
	g, err := engine.NewGame(cfg)
	if err != nil {
		return nil, err
	}

	now := opts.Now()
	r := &Room{
		code:        code,
		opts:        opts,
		onExpire:    onExpire,
		newToken:    newToken,
		events:      make(chan roomEvent, 64),
		done:        make(chan struct{}),
		config:      cfg,
		game:        g,
		phase:       protocol.RoomPhaseWaiting,
		matchNumber: 1,
		seats: [2]*seat{
			{
				token:  hostToken,
				color:  hostColor,
				player: hostPlayer,
			},
			nil,
		},
		idleDeadline:   now.Add(opts.IdleTTL),
		lastActivityAt: now,
	}

	go r.run()
	return r, nil
}

func (r *Room) Code() string {
	return r.code
}

func (r *Room) Done() <-chan struct{} {
	return r.done
}

func (r *Room) Join(player protocol.PlayerRef) (JoinResult, error) {
	reply := make(chan joinReply, 1)
	if !r.send(roomEvent{kind: evJoin, player: player, replyJoin: reply}) {
		return JoinResult{}, ErrRoomExpired
	}
	res := <-reply
	return res.res, res.err
}

func (r *Room) Attach(token string) (Attachment, error) {
	reply := make(chan attachReply, 1)
	if !r.send(roomEvent{kind: evAttach, token: token, replyAtt: reply}) {
		return Attachment{}, ErrRoomExpired
	}
	res := <-reply
	return res.att, res.err
}

func (r *Room) Detach(token string, connID uint64) {
	reply := make(chan struct{}, 1)
	if !r.send(roomEvent{kind: evDetach, token: token, connID: connID, replyEmpty: reply}) {
		return
	}
	<-reply
}

func (r *Room) Play(token string, point int) error {
	reply := make(chan error, 1)
	if !r.send(roomEvent{kind: evPlay, token: token, point: point, replyErr: reply}) {
		return ErrRoomExpired
	}
	return <-reply
}

func (r *Room) Pass(token string) error {
	reply := make(chan error, 1)
	if !r.send(roomEvent{kind: evPass, token: token, replyErr: reply}) {
		return ErrRoomExpired
	}
	return <-reply
}

func (r *Room) Resign(token string) error {
	reply := make(chan error, 1)
	if !r.send(roomEvent{kind: evResign, token: token, replyErr: reply}) {
		return ErrRoomExpired
	}
	return <-reply
}

func (r *Room) Rematch(token string) error {
	reply := make(chan error, 1)
	if !r.send(roomEvent{kind: evRematch, token: token, replyErr: reply}) {
		return ErrRoomExpired
	}
	return <-reply
}

func (r *Room) Tick() {
	reply := make(chan struct{}, 1)
	if !r.send(roomEvent{kind: evTick, replyEmpty: reply}) {
		return
	}
	<-reply
}

func (r *Room) Close() {
	reply := make(chan struct{}, 1)
	if !r.send(roomEvent{kind: evClose, replyEmpty: reply}) {
		<-r.done
		return
	}
	<-reply
	<-r.done
}

func (r *Room) send(ev roomEvent) bool {
	select {
	case r.events <- ev:
		return true
	case <-r.done:
		return false
	}
}

func (r *Room) run() {
	ticker := time.NewTicker(r.opts.TickInterval)
	defer func() {
		ticker.Stop()
		r.closeAllOutbounds()
		if r.onExpire != nil {
			r.onExpire(r.code)
		}
		close(r.done)
	}()

	for {
		select {
		case ev := <-r.events:
			if r.handleEvent(ev) {
				return
			}
		case <-ticker.C:
			if r.handleTick() {
				return
			}
		}
	}
}

func (r *Room) handleEvent(ev roomEvent) (exit bool) {
	switch ev.kind {
	case evJoin:
		res, err := r.handleJoin(ev.player)
		ev.replyJoin <- joinReply{res: res, err: err}
	case evAttach:
		att, err := r.handleAttach(ev.token)
		ev.replyAtt <- attachReply{att: att, err: err}
	case evDetach:
		r.handleDetach(ev.token, ev.connID)
		ev.replyEmpty <- struct{}{}
	case evPlay:
		ev.replyErr <- r.handleMove(ev.token, ev.point, false)
	case evPass:
		ev.replyErr <- r.handleMove(ev.token, -1, true)
	case evResign:
		ev.replyErr <- r.handleResign(ev.token)
	case evRematch:
		ev.replyErr <- r.handleRematch(ev.token)
	case evTick:
		shouldExit := r.handleTick()
		ev.replyEmpty <- struct{}{}
		return shouldExit
	case evClose:
		r.broadcastExpired()
		ev.replyEmpty <- struct{}{}
		return true
	}
	return false
}

func (r *Room) handleJoin(player protocol.PlayerRef) (JoinResult, error) {
	if r.phase != protocol.RoomPhaseWaiting || r.seats[1] != nil {
		return JoinResult{}, ErrRoomFull
	}
	tok, err := r.newToken()
	if err != nil {
		return JoinResult{}, err
	}
	guestColor := opponentColor(r.seats[0].color)
	r.seats[1] = &seat{
		token:  tok,
		color:  guestColor,
		player: player,
	}
	now := r.opts.Now()
	r.phase = protocol.RoomPhasePlaying
	r.lastActivityAt = now
	r.initClocks(now)
	r.broadcastState(now)

	return JoinResult{
		Code:      r.code,
		SeatToken: tok,
		Color:     guestColor,
	}, nil
}

func (r *Room) handleAttach(token string) (Attachment, error) {
	s := r.seatByToken(token)
	if s == nil {
		return Attachment{}, ErrInvalidToken
	}

	if s.outbound != nil {
		close(s.outbound)
	}
	r.nextConnID++
	s.connID = r.nextConnID
	s.outbound = make(chan protocol.WSServerMessage, 16)
	s.connected = true
	s.everConnected = true

	now := r.opts.Now()
	r.lastActivityAt = now
	if r.phase == protocol.RoomPhaseGracePause && r.allSeatsConnected() {
		r.phase = protocol.RoomPhasePlaying
		r.gracePlayer = ""
		r.graceDeadline = time.Time{}
		if r.clocksStarted() {
			r.activeClock = r.game.Turn().ProtocolColor()
			r.lastClockAt = now
		}
	}

	r.broadcastState(now)
	return Attachment{
		ConnID:   s.connID,
		Color:    s.color,
		Outbound: s.outbound,
	}, nil
}

func (r *Room) handleDetach(token string, connID uint64) {
	s := r.seatByToken(token)
	if s == nil || s.connID != connID {
		return
	}
	if s.outbound != nil {
		close(s.outbound)
		s.outbound = nil
	}
	s.connected = false

	now := r.opts.Now()
	if r.phase == protocol.RoomPhasePlaying {
		r.deductActiveClock(now)
		r.activeClock = ""
		r.phase = protocol.RoomPhaseGracePause
		r.gracePlayer = s.color
		r.graceDeadline = now.Add(r.opts.GracePeriod)
	}
	r.broadcastState(now)
}

func (r *Room) handleMove(token string, point int, isPass bool) error {
	s := r.seatByToken(token)
	if s == nil {
		return ErrInvalidToken
	}
	if r.phase != protocol.RoomPhasePlaying {
		return ErrRoomNotPlaying
	}
	if r.game.Turn().ProtocolColor() != s.color {
		return ErrNotYourTurn
	}

	now := r.opts.Now()
	wasTicking := r.clocksStarted()
	if wasTicking {
		r.deductActiveClock(now)
		if r.clockRemaining(s.color) <= 0 {
			r.finishByTimeout(s.color, now)
			return engine.ErrGameOver
		}
	}

	var err error
	if isPass {
		_, err = r.game.Pass()
	} else {
		b := r.game.Board()
		if point < 0 || point >= b.PointCount() {
			err = engine.ErrOutOfBounds
		} else {
			_, err = r.game.Play(engine.Point(point))
		}
	}
	if err != nil {
		r.sendToSeat(s, protocol.WSServerMessage{
			Type:  "error",
			Error: err.Error(),
		})
		return err
	}

	if r.game.Finished() {
		r.enterFinished(now)
		return nil
	}

	r.lastActivityAt = now
	if r.clocksStarted() {
		if wasTicking {
			r.addIncrement(s.color)
		}
		r.activeClock = r.game.Turn().ProtocolColor()
		r.lastClockAt = now
	}
	r.broadcastState(now)
	return nil
}

func (r *Room) handleResign(token string) error {
	s := r.seatByToken(token)
	if s == nil {
		return ErrInvalidToken
	}
	if r.phase != protocol.RoomPhasePlaying && r.phase != protocol.RoomPhaseGracePause {
		return ErrRoomNotPlaying
	}
	now := r.opts.Now()
	if r.phase == protocol.RoomPhasePlaying {
		r.deductActiveClock(now)
	}
	if _, err := r.game.Resign(engine.StoneFromColor(s.color)); err != nil {
		return err
	}
	r.enterFinished(now)
	return nil
}

func (r *Room) handleRematch(token string) error {
	s := r.seatByToken(token)
	if s == nil {
		return ErrInvalidToken
	}
	if r.phase != protocol.RoomPhaseFinished {
		return ErrRoomNotFinished
	}
	if r.seats[0] == nil || r.seats[1] == nil {
		return ErrRematchNotAllowed
	}

	s.rematchReady = true
	now := r.opts.Now()

	if r.seats[0].rematchReady && r.seats[1].rematchReady {
		g, err := engine.NewGame(r.config)
		if err != nil {
			return err
		}
		r.seats[0].color = opponentColor(r.seats[0].color)
		r.seats[1].color = opponentColor(r.seats[1].color)
		r.seats[0].rematchReady = false
		r.seats[1].rematchReady = false
		r.game = g
		r.matchNumber++
		r.phase = protocol.RoomPhasePlaying
		r.lastActivityAt = now
		r.finishedDeadline = time.Time{}
		r.gracePlayer = ""
		r.graceDeadline = time.Time{}
		r.initClocks(now)
	}

	r.broadcastState(now)
	return nil
}

func (r *Room) handleTick() (exit bool) {
	now := r.opts.Now()

	switch r.phase {
	case protocol.RoomPhaseWaiting:
		if !now.Before(r.idleDeadline) {
			r.phase = protocol.RoomPhaseExpired
			r.broadcastExpired()
			return true
		}

	case protocol.RoomPhaseFinished:
		if !now.Before(r.finishedDeadline) {
			r.phase = protocol.RoomPhaseExpired
			r.broadcastExpired()
			return true
		}

	case protocol.RoomPhaseGracePause:
		if !now.Before(r.graceDeadline) {
			if _, err := r.game.Abandon(engine.StoneFromColor(r.gracePlayer)); err == nil {
				r.enterFinished(now)
			}
			return false
		}
		if now.Sub(r.lastBroadcastAt) >= time.Second {
			r.broadcastState(now)
		}

	case protocol.RoomPhasePlaying:
		if now.Sub(r.lastActivityAt) >= r.opts.PlayingIdleTTL {
			r.phase = protocol.RoomPhaseExpired
			r.broadcastExpired()
			return true
		}
		if !r.isTimed() {
			return false
		}
		r.deductActiveClock(now)
		if r.activeClock != "" && r.clockRemaining(r.activeClock) <= 0 {
			r.finishByTimeout(r.activeClock, now)
			return false
		}
		if now.Sub(r.lastBroadcastAt) >= time.Second {
			r.broadcastState(now)
		}
	}

	return false
}

func (r *Room) finishByTimeout(flagged protocol.Color, now time.Time) {
	if _, err := r.game.Timeout(engine.StoneFromColor(flagged)); err != nil {
		return
	}
	r.enterFinished(now)
}

func (r *Room) enterFinished(now time.Time) {
	r.activeClock = ""
	r.gracePlayer = ""
	r.graceDeadline = time.Time{}
	r.phase = protocol.RoomPhaseFinished
	r.finishedDeadline = now.Add(r.opts.FinishedTTL)
	r.broadcastState(now)

	if r.opts.OnMatchFinished != nil {
		var blackRef, whiteRef protocol.PlayerRef
		for _, s := range r.seats {
			if s == nil {
				continue
			}
			if s.color == protocol.ColorBlack {
				blackRef = s.player
			} else {
				whiteRef = s.player
			}
		}
		snap := r.game.Snapshot()
		r.opts.OnMatchFinished(MatchSummary{
			RoomCode:    r.code,
			MatchNumber: r.matchNumber,
			Config:      r.config,
			Black:       blackRef,
			White:       whiteRef,
			Winner:      snap.Winner,
			EndReason:   snap.EndReason,
			Captures:    snap.Captures,
			MoveCount:   snap.MoveCount,
			FinishedAt:  now,
		})
	}
}

func (r *Room) isTimed() bool {
	return r.config.TimeControl.Kind == protocol.TimeControlFischer
}

func (r *Room) clocksStarted() bool {
	return r.isTimed() && len(r.game.History()) >= 2
}

func (r *Room) initClocks(_ time.Time) {
	if !r.isTimed() {
		r.blackMs = 0
		r.whiteMs = 0
		r.activeClock = ""
		return
	}
	r.blackMs = r.config.TimeControl.BaseMs
	r.whiteMs = r.config.TimeControl.BaseMs
	r.activeClock = ""
}

func (r *Room) deductActiveClock(now time.Time) {
	if !r.isTimed() || r.activeClock == "" {
		return
	}
	dt := now.Sub(r.lastClockAt).Milliseconds()
	if dt < 0 {
		dt = 0
	}
	r.lastClockAt = now
	if r.activeClock == protocol.ColorBlack {
		r.blackMs -= dt
		if r.blackMs < 0 {
			r.blackMs = 0
		}
	} else {
		r.whiteMs -= dt
		if r.whiteMs < 0 {
			r.whiteMs = 0
		}
	}
}

func (r *Room) addIncrement(c protocol.Color) {
	if !r.isTimed() {
		return
	}
	inc := r.config.TimeControl.IncrementMs
	if c == protocol.ColorBlack {
		r.blackMs += inc
	} else {
		r.whiteMs += inc
	}
}

func (r *Room) clockRemaining(c protocol.Color) int64 {
	if c == protocol.ColorBlack {
		return r.blackMs
	}
	return r.whiteMs
}

func (r *Room) seatByToken(token string) *seat {
	for _, s := range r.seats {
		if s != nil && s.token == token {
			return s
		}
	}
	return nil
}

func (r *Room) allSeatsConnected() bool {
	return r.seats[0] != nil && r.seats[1] != nil && r.seats[0].connected && r.seats[1].connected
}

func (r *Room) buildStateFor(recipient *seat, now time.Time) protocol.RoomState {
	seats := make([]protocol.SeatSnapshot, 0, 2)
	for _, s := range r.seats {
		if s == nil {
			continue
		}
		seats = append(seats, protocol.SeatSnapshot{
			Color:        s.color,
			Player:       s.player,
			Connected:    s.connected,
			RematchReady: s.rematchReady,
		})
	}

	var clocks *protocol.ClockSnapshot
	if r.isTimed() {
		clocks = &protocol.ClockSnapshot{
			BlackMs:     r.blackMs,
			WhiteMs:     r.whiteMs,
			ActiveColor: r.activeClock,
		}
	}

	var graceMs int64
	if r.phase == protocol.RoomPhaseGracePause && !r.graceDeadline.IsZero() {
		rem := r.graceDeadline.Sub(now).Milliseconds()
		if rem > 0 {
			graceMs = rem
		}
	}

	return protocol.RoomState{
		Code:             r.code,
		Phase:            r.phase,
		YourColor:        recipient.color,
		Seats:            seats,
		Game:             r.game.Snapshot(),
		Clocks:           clocks,
		GraceRemainingMs: graceMs,
		GracePlayer:      r.gracePlayer,
		MatchNumber:      r.matchNumber,
	}
}

func (r *Room) broadcastState(now time.Time) {
	r.lastBroadcastAt = now
	for _, s := range r.seats {
		if s == nil || s.outbound == nil {
			continue
		}
		st := r.buildStateFor(s, now)
		r.sendToSeat(s, protocol.WSServerMessage{
			Type:  "state",
			State: &st,
		})
	}
}

func (r *Room) broadcastExpired() {
	for _, s := range r.seats {
		if s == nil || s.outbound == nil {
			continue
		}
		r.sendToSeat(s, protocol.WSServerMessage{Type: "expired"})
	}
}

func (r *Room) sendToSeat(s *seat, msg protocol.WSServerMessage) {
	if s.outbound == nil {
		return
	}
	select {
	case s.outbound <- msg:
	default:
		// Drop the slowest queued frame so a stalled client cannot block the room actor.
		select {
		case <-s.outbound:
		default:
		}
		select {
		case s.outbound <- msg:
		default:
		}
	}
}

func (r *Room) closeAllOutbounds() {
	for _, s := range r.seats {
		if s != nil && s.outbound != nil {
			close(s.outbound)
			s.outbound = nil
		}
	}
}

func opponentColor(c protocol.Color) protocol.Color {
	if c == protocol.ColorBlack {
		return protocol.ColorWhite
	}
	return protocol.ColorBlack
}
