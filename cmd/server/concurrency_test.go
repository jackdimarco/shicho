package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/jackdimarco/shicho/internal/protocol"
	"github.com/jackdimarco/shicho/internal/room"
)

func readErrorMsg(t *testing.T, conn *websocket.Conn) protocol.WSServerMessage {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		var msg protocol.WSServerMessage
		if err := wsjson.Read(ctx, conn, &msg); err != nil {
			t.Fatalf("wsjson.Read: %v", err)
		}
		if msg.Type == "error" {
			return msg
		}
	}
}

func TestServerConcurrentRoomsAndMatches(t *testing.T) {
	const numRooms = 12

	mgr := room.NewManager(room.Options{TickInterval: time.Hour, MaxRooms: 32})
	defer mgr.Close()

	srv := httptest.NewServer(newHandler(mgr, serverConfig{}))
	defer srv.Close()

	var wg sync.WaitGroup
	errs := make(chan error, numRooms)

	for i := range numRooms {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			createResp := postJSON(t, srv.URL+"/api/rooms", protocol.CreateRoomRequest{
				Config:      smallConfig(),
				DisplayName: fmt.Sprintf("Host-%d", idx),
			})
			defer createResp.Body.Close()
			if createResp.StatusCode != http.StatusCreated {
				errs <- fmt.Errorf("room %d create status = %d", idx, createResp.StatusCode)
				return
			}
			var created protocol.CreateRoomResponse
			if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
				errs <- fmt.Errorf("room %d decode create: %w", idx, err)
				return
			}

			joinResp := postJSON(t, srv.URL+"/api/rooms/"+created.Code+"/join", protocol.JoinRoomRequest{
				DisplayName: fmt.Sprintf("Guest-%d", idx),
			})
			defer joinResp.Body.Close()
			if joinResp.StatusCode != http.StatusOK {
				errs <- fmt.Errorf("room %d join status = %d", idx, joinResp.StatusCode)
				return
			}
			var joined protocol.JoinRoomResponse
			if err := json.NewDecoder(joinResp.Body).Decode(&joined); err != nil {
				errs <- fmt.Errorf("room %d decode join: %w", idx, err)
				return
			}

			hostConn := dialRoomWS(t, srv, created.Code, created.SeatToken)
			defer hostConn.Close(websocket.StatusNormalClosure, "")
			guestConn := dialRoomWS(t, srv, created.Code, joined.SeatToken)
			defer guestConn.Close(websocket.StatusNormalClosure, "")

			_ = readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
				return s.Phase == protocol.RoomPhasePlaying
			})
			_ = readStateUntil(t, guestConn, func(s protocol.RoomState) bool {
				return s.Phase == protocol.RoomPhasePlaying
			})

			sendMove(t, hostConn, 1)
			_ = readStateUntil(t, guestConn, func(s protocol.RoomState) bool { return s.Game.MoveCount == 1 })
			sendMove(t, guestConn, 0)
			_ = readStateUntil(t, hostConn, func(s protocol.RoomState) bool { return s.Game.MoveCount == 2 })
			sendMove(t, hostConn, 5)

			fin := readStateUntil(t, guestConn, func(s protocol.RoomState) bool {
				return s.Phase == protocol.RoomPhaseFinished
			})
			if fin.Game.Winner != protocol.ColorBlack {
				errs <- fmt.Errorf("room %d winner = %q, want black", idx, fin.Game.Winner)
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func TestServerWSProtocolErrorsResignAndDoublePass(t *testing.T) {
	mgr := room.NewManager(room.Options{TickInterval: time.Hour})
	defer mgr.Close()

	srv := httptest.NewServer(newHandler(mgr, serverConfig{}))
	defer srv.Close()

	createResp := postJSON(t, srv.URL+"/api/rooms", protocol.CreateRoomRequest{Config: smallConfig()})
	var created protocol.CreateRoomResponse
	_ = json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	badURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws/rooms/" + created.Code + "?token=wrong-token"
	badCtx, badCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer badCancel()
	if conn, resp, err := websocket.Dial(badCtx, badURL, nil); err == nil {
		conn.Close(websocket.StatusNormalClosure, "")
		t.Fatalf("expected invalid token dial to fail")
	} else if resp != nil && resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("invalid token status = %d, want 401", resp.StatusCode)
	}

	joinResp := postJSON(t, srv.URL+"/api/rooms/"+created.Code+"/join", protocol.JoinRoomRequest{})
	var joined protocol.JoinRoomResponse
	_ = json.NewDecoder(joinResp.Body).Decode(&joined)
	joinResp.Body.Close()

	hostConn := dialRoomWS(t, srv, created.Code, created.SeatToken)
	defer hostConn.Close(websocket.StatusNormalClosure, "")
	guestConn := dialRoomWS(t, srv, created.Code, joined.SeatToken)
	defer guestConn.Close(websocket.StatusNormalClosure, "")

	_ = readStateUntil(t, hostConn, func(s protocol.RoomState) bool { return s.Phase == protocol.RoomPhasePlaying })
	_ = readStateUntil(t, guestConn, func(s protocol.RoomState) bool { return s.Phase == protocol.RoomPhasePlaying })

	sendMove(t, guestConn, 12)
	sendMove(t, hostConn, 12)
	afterM1 := readStateUntil(t, guestConn, func(s protocol.RoomState) bool { return s.Game.MoveCount == 1 })
	if afterM1.Game.LastMove == nil || afterM1.Game.LastMove.Player != protocol.ColorBlack {
		t.Fatalf("expected out-of-turn guest move ignored and host black move applied")
	}

	sendMove(t, guestConn, 12)
	errOccupied := readErrorMsg(t, guestConn)
	if errOccupied.Error == "" {
		t.Fatalf("expected error message for occupied intersection")
	}

	pingCtx, pingCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer pingCancel()
	if err := wsjson.Write(pingCtx, guestConn, protocol.WSClientMessage{Type: "ping"}); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	for {
		var pong protocol.WSServerMessage
		if err := wsjson.Read(pingCtx, guestConn, &pong); err != nil {
			t.Fatalf("read pong: %v", err)
		}
		if pong.Type == "pong" {
			break
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, guestConn, protocol.WSClientMessage{Type: "resign"}); err != nil {
		t.Fatalf("write resign: %v", err)
	}
	resigned := readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.Phase == protocol.RoomPhaseFinished
	})
	if resigned.Game.EndReason != protocol.EndReasonResign || resigned.Game.Winner != protocol.ColorBlack {
		t.Fatalf("unexpected resign outcome: reason=%q winner=%q", resigned.Game.EndReason, resigned.Game.Winner)
	}

	_ = wsjson.Write(ctx, hostConn, protocol.WSClientMessage{Type: "rematch"})
	_ = wsjson.Write(ctx, guestConn, protocol.WSClientMessage{Type: "rematch"})
	m2Host := readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.MatchNumber == 2 && s.Phase == protocol.RoomPhasePlaying
	})
	_ = readStateUntil(t, guestConn, func(s protocol.RoomState) bool {
		return s.MatchNumber == 2 && s.Phase == protocol.RoomPhasePlaying
	})

	blackConn, whiteConn := guestConn, hostConn
	if m2Host.YourColor == protocol.ColorBlack {
		blackConn, whiteConn = hostConn, guestConn
	}
	if err := wsjson.Write(ctx, blackConn, protocol.WSClientMessage{Type: "pass"}); err != nil {
		t.Fatalf("write pass 1: %v", err)
	}
	_ = readStateUntil(t, whiteConn, func(s protocol.RoomState) bool { return s.Game.MoveCount == 1 })
	if err := wsjson.Write(ctx, whiteConn, protocol.WSClientMessage{Type: "pass"}); err != nil {
		t.Fatalf("write pass 2: %v", err)
	}
	passedOut := readStateUntil(t, blackConn, func(s protocol.RoomState) bool {
		return s.Phase == protocol.RoomPhaseFinished
	})
	if passedOut.Game.EndReason != protocol.EndReasonDraw || passedOut.Game.Winner != "" {
		t.Fatalf("end reason = %q winner = %q, want draw with empty winner", passedOut.Game.EndReason, passedOut.Game.Winner)
	}
}

func TestServerFischerClockStartsOnMoveThreeOverWS(t *testing.T) {
	mgr := room.NewManager(room.Options{TickInterval: 25 * time.Millisecond})
	defer mgr.Close()

	srv := httptest.NewServer(newHandler(mgr, serverConfig{}))
	defer srv.Close()

	cfg := smallConfig()
	cfg.TimeControl = protocol.TimeControl{
		Kind:        protocol.TimeControlFischer,
		BaseMs:      protocol.MinFischerBaseMs,
		IncrementMs: 2_000,
	}

	createResp := postJSON(t, srv.URL+"/api/rooms", protocol.CreateRoomRequest{Config: cfg})
	var created protocol.CreateRoomResponse
	_ = json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	joinResp := postJSON(t, srv.URL+"/api/rooms/"+created.Code+"/join", protocol.JoinRoomRequest{})
	var joined protocol.JoinRoomResponse
	_ = json.NewDecoder(joinResp.Body).Decode(&joined)
	joinResp.Body.Close()

	hostConn := dialRoomWS(t, srv, created.Code, created.SeatToken)
	defer hostConn.Close(websocket.StatusNormalClosure, "")
	guestConn := dialRoomWS(t, srv, created.Code, joined.SeatToken)
	defer guestConn.Close(websocket.StatusNormalClosure, "")

	startState := readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.Phase == protocol.RoomPhasePlaying
	})
	if startState.Clocks == nil || startState.Clocks.ActiveColor != "" {
		t.Fatalf("expected clocks paused before move 2, got %+v", startState.Clocks)
	}

	sendMove(t, hostConn, 6)
	afterM1 := readStateUntil(t, guestConn, func(s protocol.RoomState) bool { return s.Game.MoveCount == 1 })
	if afterM1.Clocks == nil || afterM1.Clocks.ActiveColor != "" {
		t.Fatalf("expected clocks still paused after black move 1, got %+v", afterM1.Clocks)
	}

	sendMove(t, guestConn, 18)
	afterM2 := readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.Game.MoveCount == 2 && s.Clocks != nil && s.Clocks.ActiveColor == protocol.ColorBlack
	})
	if afterM2.Clocks.BlackMs != protocol.MinFischerBaseMs {
		t.Fatalf("BlackMs at clock start = %d, want %d", afterM2.Clocks.BlackMs, protocol.MinFischerBaseMs)
	}

	ticked := readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.Clocks != nil && s.Clocks.BlackMs < protocol.MinFischerBaseMs
	})
	if ticked.Clocks.ActiveColor != protocol.ColorBlack {
		t.Fatalf("ActiveColor after tick = %q, want black", ticked.Clocks.ActiveColor)
	}
}
