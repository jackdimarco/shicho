package room_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackdimarco/shicho/internal/protocol"
	"github.com/jackdimarco/shicho/internal/room"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 11, 20, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

func testConfig(timed bool) protocol.GameConfig {
	tc := protocol.TimeControl{Kind: protocol.TimeControlUnlimited}
	if timed {
		tc = protocol.TimeControl{
			Kind:        protocol.TimeControlFischer,
			BaseMs:      60_000,
			IncrementMs: 2_000,
		}
	}
	return protocol.GameConfig{
		BoardSize:     5,
		CaptureTarget: 1,
		Opening:       protocol.OpeningEmpty,
		TimeControl:   tc,
		HostColor:     protocol.HostColorBlack,
	}
}

func drainLatestState(t *testing.T, ch <-chan protocol.WSServerMessage) protocol.RoomState {
	t.Helper()
	var latest *protocol.RoomState
	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				t.Fatal("outbound channel closed unexpectedly")
			}
			if msg.Type == "state" && msg.State != nil {
				latest = msg.State
			}
		default:
			if latest != nil {
				return *latest
			}
			select {
			case msg, ok := <-ch:
				if !ok {
					t.Fatal("outbound channel closed unexpectedly")
				}
				if msg.Type == "state" && msg.State != nil {
					return *msg.State
				}
			case <-time.After(time.Second):
				t.Fatal("timed out waiting for room state")
			}
		}
	}
}

func TestRoomFullMatchAndRematchColorSwap(t *testing.T) {
	clk := newFakeClock()
	var summaries []room.MatchSummary
	mgr := room.NewManager(room.Options{
		Now:          clk.Now,
		TickInterval: time.Hour,
		OnMatchFinished: func(s room.MatchSummary) {
			summaries = append(summaries, s)
		},
	})
	defer mgr.Close()

	host, err := mgr.CreateRoom(testConfig(false), "Alice")
	if err != nil {
		t.Fatalf("CreateRoom failed: %v", err)
	}
	if host.Color != protocol.ColorBlack {
		t.Fatalf("host color = %q, want black", host.Color)
	}

	r, err := mgr.GetRoom(host.Code)
	if err != nil {
		t.Fatalf("GetRoom failed: %v", err)
	}
	hostAtt, err := r.Attach(host.SeatToken)
	if err != nil {
		t.Fatalf("host Attach failed: %v", err)
	}
	st := drainLatestState(t, hostAtt.Outbound)
	if st.Phase != protocol.RoomPhaseWaiting {
		t.Fatalf("initial phase = %q, want waiting", st.Phase)
	}

	guest, err := mgr.JoinRoom(host.Code, "Bob")
	if err != nil {
		t.Fatalf("JoinRoom failed: %v", err)
	}
	if guest.Color != protocol.ColorWhite {
		t.Fatalf("guest color = %q, want white", guest.Color)
	}

	if _, err := mgr.JoinRoom(host.Code, "Charlie"); !errors.Is(err, room.ErrRoomFull) {
		t.Fatalf("third JoinRoom err = %v, want ErrRoomFull", err)
	}

	guestAtt, err := r.Attach(guest.SeatToken)
	if err != nil {
		t.Fatalf("guest Attach failed: %v", err)
	}
	_ = drainLatestState(t, guestAtt.Outbound)

	// Out-of-turn play is rejected.
	if err := r.Play(guest.SeatToken, 12); !errors.Is(err, room.ErrNotYourTurn) {
		t.Fatalf("out-of-turn Play err = %v, want ErrNotYourTurn", err)
	}

	// Black captures White in corner (0,0):
	// B(0,1)=1, W(0,0)=0, B(1,0)=5 -> captures W at 0 -> Black wins first-to-1.
	if err := r.Play(host.SeatToken, 1); err != nil {
		t.Fatalf("B(0,1) failed: %v", err)
	}
	if err := r.Play(guest.SeatToken, 0); err != nil {
		t.Fatalf("W(0,0) failed: %v", err)
	}
	if err := r.Play(host.SeatToken, 5); err != nil {
		t.Fatalf("B(1,0) capture failed: %v", err)
	}

	fin := drainLatestState(t, hostAtt.Outbound)
	if fin.Phase != protocol.RoomPhaseFinished {
		t.Fatalf("phase = %q, want finished", fin.Phase)
	}
	if fin.Game.Winner != protocol.ColorBlack || fin.Game.EndReason != protocol.EndReasonCaptureTarget {
		t.Fatalf("winner/reason = %q/%q, want black/capture_target", fin.Game.Winner, fin.Game.EndReason)
	}
	if len(summaries) != 1 || summaries[0].Winner != protocol.ColorBlack || summaries[0].Black.DisplayName != "Alice" {
		t.Fatalf("unexpected MatchSummary: %+v", summaries)
	}

	// Both players vote rematch -> colors swap and matchNumber increments.
	if err := r.Rematch(host.SeatToken); err != nil {
		t.Fatalf("host Rematch failed: %v", err)
	}
	if err := r.Rematch(guest.SeatToken); err != nil {
		t.Fatalf("guest Rematch failed: %v", err)
	}

	rematchHost := drainLatestState(t, hostAtt.Outbound)
	rematchGuest := drainLatestState(t, guestAtt.Outbound)
	if rematchHost.Phase != protocol.RoomPhasePlaying || rematchHost.MatchNumber != 2 {
		t.Fatalf("rematch state = %+v", rematchHost)
	}
	if rematchHost.YourColor != protocol.ColorWhite || rematchGuest.YourColor != protocol.ColorBlack {
		t.Fatalf("colors did not swap: host=%q guest=%q", rematchHost.YourColor, rematchGuest.YourColor)
	}
}

func TestRoomFischerClockTimeoutAndIncrement(t *testing.T) {
	clk := newFakeClock()
	mgr := room.NewManager(room.Options{
		Now:          clk.Now,
		TickInterval: time.Hour,
	})
	defer mgr.Close()

	host, err := mgr.CreateRoom(testConfig(true), "Black")
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	guest, err := mgr.JoinRoom(host.Code, "White")
	if err != nil {
		t.Fatalf("JoinRoom: %v", err)
	}
	r, _ := mgr.GetRoom(host.Code)
	hostAtt, _ := r.Attach(host.SeatToken)
	_, _ = r.Attach(guest.SeatToken)

	// Opening moves (moves 1 and 2) keep clocks paused until both players move.
	clk.Advance(20 * time.Second)
	r.Tick()
	if err := r.Play(host.SeatToken, 12); err != nil {
		t.Fatalf("Play move 1: %v", err)
	}
	clk.Advance(15 * time.Second)
	r.Tick()
	if err := r.Play(guest.SeatToken, 6); err != nil {
		t.Fatalf("Play move 2: %v", err)
	}
	afterOpen := drainLatestState(t, hostAtt.Outbound)
	if afterOpen.Clocks == nil || afterOpen.Clocks.BlackMs != 60_000 || afterOpen.Clocks.WhiteMs != 60_000 || afterOpen.Clocks.ActiveColor != protocol.ColorBlack {
		t.Fatalf("clocks after opening = %+v, want 60000/60000 active=black", afterOpen.Clocks)
	}

	// Black thinks 5s on move 3 then plays -> 60s - 5s + 2s = 57s.
	clk.Advance(5 * time.Second)
	if err := r.Play(host.SeatToken, 13); err != nil {
		t.Fatalf("Play move 3: %v", err)
	}
	st := drainLatestState(t, hostAtt.Outbound)
	if st.Clocks == nil || st.Clocks.BlackMs != 57_000 || st.Clocks.ActiveColor != protocol.ColorWhite {
		t.Fatalf("clocks after move = %+v, want black=57000 active=white", st.Clocks)
	}

	// White runs out of time after 61s.
	clk.Advance(61 * time.Second)
	r.Tick()

	fin := drainLatestState(t, hostAtt.Outbound)
	if fin.Phase != protocol.RoomPhaseFinished || fin.Game.EndReason != protocol.EndReasonTimeout || fin.Game.Winner != protocol.ColorBlack {
		t.Fatalf("expected white timeout loss, got phase=%q winner=%q reason=%q", fin.Phase, fin.Game.Winner, fin.Game.EndReason)
	}
}

func TestRoomDisconnectGraceReconnectAndAbandon(t *testing.T) {
	clk := newFakeClock()
	mgr := room.NewManager(room.Options{
		Now:          clk.Now,
		TickInterval: time.Hour,
		GracePeriod:  60 * time.Second,
	})
	defer mgr.Close()

	host, _ := mgr.CreateRoom(testConfig(true), "Host")
	guest, _ := mgr.JoinRoom(host.Code, "Guest")
	r, _ := mgr.GetRoom(host.Code)
	hostAtt, _ := r.Attach(host.SeatToken)
	guestAtt, _ := r.Attach(guest.SeatToken)

	// Complete opening moves so clocks begin ticking on Black's turn.
	_ = r.Play(host.SeatToken, 12)
	_ = r.Play(guest.SeatToken, 6)

	// Black uses 10s, then White disconnects -> enters grace_pause and freezes Black's clock at 50s.
	clk.Advance(10 * time.Second)
	r.Detach(guest.SeatToken, guestAtt.ConnID)

	paused := drainLatestState(t, hostAtt.Outbound)
	if paused.Phase != protocol.RoomPhaseGracePause || paused.GracePlayer != protocol.ColorWhite {
		t.Fatalf("expected grace_pause for white, got %+v", paused)
	}
	if paused.Clocks == nil || paused.Clocks.BlackMs != 50_000 || paused.Clocks.ActiveColor != "" {
		t.Fatalf("clock should pause at 50000, got %+v", paused.Clocks)
	}

	// 30s pass while disconnected; White reconnects before 60s -> resumes with Black still at 50s!
	clk.Advance(30 * time.Second)
	guestAtt2, err := r.Attach(guest.SeatToken)
	if err != nil {
		t.Fatalf("reconnect Attach: %v", err)
	}
	resumed := drainLatestState(t, hostAtt.Outbound)
	if resumed.Phase != protocol.RoomPhasePlaying || resumed.Clocks.BlackMs != 50_000 || resumed.Clocks.ActiveColor != protocol.ColorBlack {
		t.Fatalf("expected resumed playing at 50s, got %+v", resumed)
	}

	// Disconnect again and let the full 60s grace expire -> White forfeits by abandon.
	r.Detach(guest.SeatToken, guestAtt2.ConnID)
	clk.Advance(61 * time.Second)
	r.Tick()

	abandoned := drainLatestState(t, hostAtt.Outbound)
	if abandoned.Phase != protocol.RoomPhaseFinished || abandoned.Game.EndReason != protocol.EndReasonAbandon || abandoned.Game.Winner != protocol.ColorBlack {
		t.Fatalf("expected abandon win for black, got phase=%q winner=%q reason=%q", abandoned.Phase, abandoned.Game.Winner, abandoned.Game.EndReason)
	}
}

func TestRoomIdleTTLExpirationAndCleanup(t *testing.T) {
	clk := newFakeClock()
	mgr := room.NewManager(room.Options{
		Now:          clk.Now,
		TickInterval: time.Hour,
		IdleTTL:      10 * time.Minute,
	})
	defer mgr.Close()

	host, err := mgr.CreateRoom(testConfig(false), "Solo")
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	r, err := mgr.GetRoom(host.Code)
	if err != nil {
		t.Fatalf("GetRoom: %v", err)
	}
	if mgr.Count() != 1 {
		t.Fatalf("Count = %d, want 1", mgr.Count())
	}

	clk.Advance(11 * time.Minute)
	r.Tick()
	<-r.Done()

	if mgr.Count() != 0 {
		t.Fatalf("expired room not reaped; Count = %d", mgr.Count())
	}
	if _, err := mgr.GetRoom(host.Code); !errors.Is(err, room.ErrRoomNotFound) {
		t.Fatalf("GetRoom after expiry err = %v, want ErrRoomNotFound", err)
	}
}

func TestRoomStaleDetachIgnoredAfterFastRefresh(t *testing.T) {
	clk := newFakeClock()
	mgr := room.NewManager(room.Options{
		Now:          clk.Now,
		TickInterval: time.Hour,
	})
	defer mgr.Close()

	host, _ := mgr.CreateRoom(testConfig(false), "Host")
	guest, _ := mgr.JoinRoom(host.Code, "Guest")
	r, _ := mgr.GetRoom(host.Code)
	hostAtt1, _ := r.Attach(host.SeatToken)
	_, _ = r.Attach(guest.SeatToken)

	// New tab/refresh attaches BEFORE old socket's Detach fires.
	hostAtt2, err := r.Attach(host.SeatToken)
	if err != nil {
		t.Fatalf("second Attach: %v", err)
	}
	r.Detach(host.SeatToken, hostAtt1.ConnID)

	st := drainLatestState(t, hostAtt2.Outbound)
	if st.Phase != protocol.RoomPhasePlaying {
		t.Fatalf("stale detach should not pause room; phase = %q", st.Phase)
	}
}

func TestManagerMaxRoomsAndPlayingIdleExpiry(t *testing.T) {
	clk := newFakeClock()
	mgr := room.NewManager(room.Options{
		Now:            clk.Now,
		TickInterval:   time.Hour,
		MaxRooms:       1,
		PlayingIdleTTL: 30 * time.Minute,
	})
	defer mgr.Close()

	host, err := mgr.CreateRoom(testConfig(false), "Host")
	if err != nil {
		t.Fatalf("first CreateRoom: %v", err)
	}
	if _, err := mgr.CreateRoom(testConfig(false), "Overflow"); !errors.Is(err, room.ErrServerFull) {
		t.Fatalf("second CreateRoom err = %v, want ErrServerFull", err)
	}

	if _, err := mgr.JoinRoom(host.Code, "Guest"); err != nil {
		t.Fatalf("JoinRoom: %v", err)
	}
	r, _ := mgr.GetRoom(host.Code)

	clk.Advance(31 * time.Minute)
	r.Tick()
	<-r.Done()

	if mgr.Count() != 0 {
		t.Fatalf("idle playing room was not reaped; Count = %d", mgr.Count())
	}
}
