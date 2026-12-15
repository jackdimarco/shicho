package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/jackdimarco/shicho/internal/protocol"
	"github.com/jackdimarco/shicho/internal/room"
)

func smallConfig() protocol.GameConfig {
	return protocol.GameConfig{
		BoardSize:     5,
		CaptureTarget: 1,
		Opening:       protocol.OpeningEmpty,
		TimeControl:   protocol.TimeControl{Kind: protocol.TimeControlUnlimited},
		HostColor:     protocol.HostColorBlack,
	}
}

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}

func dialRoomWS(t *testing.T, srv *httptest.Server, code, token string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws/rooms/" + code + "?token=" + token
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial %s: %v", wsURL, err)
	}
	return conn
}

func readStateUntil(t *testing.T, conn *websocket.Conn, pred func(protocol.RoomState) bool) protocol.RoomState {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		var msg protocol.WSServerMessage
		if err := wsjson.Read(ctx, conn, &msg); err != nil {
			t.Fatalf("wsjson.Read: %v", err)
		}
		if msg.Type == "state" && msg.State != nil && pred(*msg.State) {
			return *msg.State
		}
	}
}

func sendMove(t *testing.T, conn *websocket.Conn, pt int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, conn, protocol.WSClientMessage{Type: "play", Point: &pt}); err != nil {
		t.Fatalf("wsjson.Write play: %v", err)
	}
}

func TestServerFullTwoPlayerWebSocketMatch(t *testing.T) {
	mgr := room.NewManager(room.Options{TickInterval: time.Hour})
	defer mgr.Close()

	srv := httptest.NewServer(newHandler(mgr, serverConfig{}))
	defer srv.Close()

	createResp := postJSON(t, srv.URL+"/api/rooms", protocol.CreateRoomRequest{
		Config:      smallConfig(),
		DisplayName: "Alice",
	})
	defer createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want 201", createResp.StatusCode)
	}
	var created protocol.CreateRoomResponse
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create: %v", err)
	}

	hostConn := dialRoomWS(t, srv, created.Code, created.SeatToken)
	defer hostConn.Close(websocket.StatusNormalClosure, "")
	_ = readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.Phase == protocol.RoomPhaseWaiting
	})

	joinResp := postJSON(t, srv.URL+"/api/rooms/"+created.Code+"/join", protocol.JoinRoomRequest{
		DisplayName: "Bob",
	})
	defer joinResp.Body.Close()
	if joinResp.StatusCode != http.StatusOK {
		t.Fatalf("join status = %d, want 200", joinResp.StatusCode)
	}
	var joined protocol.JoinRoomResponse
	if err := json.NewDecoder(joinResp.Body).Decode(&joined); err != nil {
		t.Fatalf("decode join: %v", err)
	}

	guestConn := dialRoomWS(t, srv, created.Code, joined.SeatToken)
	defer guestConn.Close(websocket.StatusNormalClosure, "")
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
	if fin.Game.Winner != protocol.ColorBlack || fin.Game.EndReason != protocol.EndReasonCaptureTarget {
		t.Fatalf("unexpected finish state: winner=%q reason=%q", fin.Game.Winner, fin.Game.EndReason)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = wsjson.Write(ctx, hostConn, protocol.WSClientMessage{Type: "rematch"})
	_ = wsjson.Write(ctx, guestConn, protocol.WSClientMessage{Type: "rematch"})

	rematch := readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.MatchNumber == 2 && s.Phase == protocol.RoomPhasePlaying
	})
	if rematch.YourColor != protocol.ColorWhite {
		t.Fatalf("expected host color swapped to white, got %q", rematch.YourColor)
	}
}

func TestServerDisconnectGraceAndReconnectOverWS(t *testing.T) {
	mgr := room.NewManager(room.Options{
		TickInterval: time.Hour,
		GracePeriod:  30 * time.Second,
	})
	defer mgr.Close()

	srv := httptest.NewServer(newHandler(mgr, serverConfig{}))
	defer srv.Close()

	createResp := postJSON(t, srv.URL+"/api/rooms", protocol.CreateRoomRequest{Config: smallConfig()})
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

	_ = readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.Phase == protocol.RoomPhasePlaying && len(s.Seats) == 2 && s.Seats[1].Connected
	})

	_ = guestConn.Close(websocket.StatusGoingAway, "refresh")

	paused := readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.Phase == protocol.RoomPhaseGracePause
	})
	if paused.GracePlayer != protocol.ColorWhite {
		t.Fatalf("GracePlayer = %q, want white", paused.GracePlayer)
	}

	guestConn2 := dialRoomWS(t, srv, created.Code, joined.SeatToken)
	defer guestConn2.Close(websocket.StatusNormalClosure, "")

	resumed := readStateUntil(t, hostConn, func(s protocol.RoomState) bool {
		return s.Phase == protocol.RoomPhasePlaying
	})
	if !resumed.Seats[1].Connected {
		t.Fatalf("expected guest connected after reconnect")
	}
}

func TestServerHTTPErrorsAndSPAFallback(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>shicho</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte("console.log(1)"), 0o600); err != nil {
		t.Fatal(err)
	}

	mgr := room.NewManager(room.Options{TickInterval: time.Hour})
	defer mgr.Close()
	srv := httptest.NewServer(newHandler(mgr, serverConfig{StaticDir: dir}))
	defer srv.Close()

	badCfg := postJSON(t, srv.URL+"/api/rooms", protocol.CreateRoomRequest{
		Config: protocol.GameConfig{BoardSize: 19, CaptureTarget: 1},
	})
	badCfg.Body.Close()
	if badCfg.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid config status = %d, want 400", badCfg.StatusCode)
	}

	missing := postJSON(t, srv.URL+"/api/rooms/ZZZZZZ/join", protocol.JoinRoomRequest{})
	missing.Body.Close()
	if missing.StatusCode != http.StatusNotFound {
		t.Fatalf("missing room status = %d, want 404", missing.StatusCode)
	}

	spaResp, err := http.Get(srv.URL + "/room/ABCDEF")
	if err != nil {
		t.Fatalf("GET /room/ABCDEF: %v", err)
	}
	spaResp.Body.Close()
	if spaResp.StatusCode != http.StatusOK {
		t.Fatalf("SPA fallback status = %d, want 200", spaResp.StatusCode)
	}

	apiMissing, err := http.Get(srv.URL + "/api/nope")
	if err != nil {
		t.Fatalf("GET /api/nope: %v", err)
	}
	apiMissing.Body.Close()
	if apiMissing.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown API status = %d, want 404", apiMissing.StatusCode)
	}
}

func TestResolveListenAddr(t *testing.T) {
	if got := resolveListenAddr("127.0.0.1:9000", "3000"); got != "127.0.0.1:9000" {
		t.Fatalf("explicit SHICHO_ADDR = %q, want 127.0.0.1:9000", got)
	}
	if got := resolveListenAddr("", "3000"); got != ":3000" {
		t.Fatalf("PORT fallback = %q, want :3000", got)
	}
	if got := resolveListenAddr("", ":4000"); got != ":4000" {
		t.Fatalf("colon PORT = %q, want :4000", got)
	}
	if got := resolveListenAddr("", ""); got != ":8080" {
		t.Fatalf("default addr = %q, want :8080", got)
	}
}

func TestServerPrecompressedGzipAndRoomCap(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>shicho</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shicho.wasm"), []byte("raw-wasm"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shicho.wasm.gz"), []byte("gz-wasm"), 0o600); err != nil {
		t.Fatal(err)
	}

	mgr := room.NewManager(room.Options{TickInterval: time.Hour, MaxRooms: 1})
	defer mgr.Close()
	srv := httptest.NewServer(newHandler(mgr, serverConfig{StaticDir: dir}))
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/shicho.wasm", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET /shicho.wasm: %v", err)
	}
	resp.Body.Close()
	if resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", resp.Header.Get("Content-Encoding"))
	}
	if !strings.Contains(resp.Header.Get("Content-Type"), "application/wasm") {
		t.Fatalf("Content-Type = %q, want application/wasm", resp.Header.Get("Content-Type"))
	}

	first := postJSON(t, srv.URL+"/api/rooms", protocol.CreateRoomRequest{Config: smallConfig()})
	first.Body.Close()
	if first.StatusCode != http.StatusCreated {
		t.Fatalf("first room status = %d, want 201", first.StatusCode)
	}
	second := postJSON(t, srv.URL+"/api/rooms", protocol.CreateRoomRequest{Config: smallConfig()})
	second.Body.Close()
	if second.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("overflow room status = %d, want 503", second.StatusCode)
	}
}
