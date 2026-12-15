package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/jackdimarco/shicho/internal/protocol"
	"github.com/jackdimarco/shicho/internal/room"
)

const (
	maxHTTPBodyBytes = 16 * 1024
	maxWSReadBytes   = 4 * 1024
	wsWriteTimeout   = 5 * time.Second
	wsPingInterval   = 25 * time.Second
	wsPingTimeout    = 10 * time.Second
)

type serverConfig struct {
	StaticDir      string
	AllowedOrigins []string
}

type errorEnvelope struct {
	Error string `json:"error"`
}

func newHandler(mgr *room.Manager, cfg serverConfig) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":          "ok",
			"protocolVersion": protocol.ProtocolVersion,
			"activeRooms":     mgr.Count(),
		})
	})

	mux.HandleFunc("POST /api/rooms", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxHTTPBodyBytes)
		var req protocol.CreateRoomRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, errorEnvelope{Error: "invalid json payload"})
			return
		}
		res, err := mgr.CreateRoom(req.Config, req.DisplayName)
		if err != nil {
			if errors.Is(err, room.ErrServerFull) {
				writeJSON(w, http.StatusServiceUnavailable, errorEnvelope{Error: err.Error()})
				return
			}
			writeJSON(w, http.StatusBadRequest, errorEnvelope{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, protocol.CreateRoomResponse{
			Code:      res.Code,
			SeatToken: res.SeatToken,
			Color:     res.Color,
			SharePath: "/room/" + res.Code,
		})
	})

	mux.HandleFunc("POST /api/rooms/{code}/join", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		r.Body = http.MaxBytesReader(w, r.Body, maxHTTPBodyBytes)
		var req protocol.JoinRoomRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, errorEnvelope{Error: "invalid json payload"})
			return
		}
		res, err := mgr.JoinRoom(code, req.DisplayName)
		if err != nil {
			switch {
			case errors.Is(err, room.ErrRoomNotFound):
				writeJSON(w, http.StatusNotFound, errorEnvelope{Error: err.Error()})
			case errors.Is(err, room.ErrRoomFull), errors.Is(err, room.ErrRoomExpired):
				writeJSON(w, http.StatusConflict, errorEnvelope{Error: err.Error()})
			default:
				writeJSON(w, http.StatusInternalServerError, errorEnvelope{Error: "failed to join room"})
			}
			return
		}
		writeJSON(w, http.StatusOK, protocol.JoinRoomResponse{
			Code:      res.Code,
			SeatToken: res.SeatToken,
			Color:     res.Color,
		})
	})

	mux.HandleFunc("GET /ws/rooms/{code}", func(w http.ResponseWriter, r *http.Request) {
		handleRoomWS(w, r, mgr, cfg.AllowedOrigins)
	})

	if cfg.StaticDir != "" {
		mux.Handle("/", newSPAHandler(cfg.StaticDir))
	}

	return mux
}

func handleRoomWS(w http.ResponseWriter, r *http.Request, mgr *room.Manager, allowedOrigins []string) {
	code := r.PathValue("code")
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if token == "" {
		writeJSON(w, http.StatusUnauthorized, errorEnvelope{Error: "missing seat token"})
		return
	}

	rm, err := mgr.GetRoom(code)
	if err != nil {
		writeJSON(w, http.StatusNotFound, errorEnvelope{Error: err.Error()})
		return
	}

	att, err := rm.Attach(token)
	if err != nil {
		status := http.StatusUnauthorized
		if errors.Is(err, room.ErrRoomExpired) {
			status = http.StatusGone
		}
		writeJSON(w, status, errorEnvelope{Error: err.Error()})
		return
	}

	acceptOpts := &websocket.AcceptOptions{}
	if len(allowedOrigins) > 0 {
		acceptOpts.OriginPatterns = allowedOrigins
	} else {
		acceptOpts.OriginPatterns = []string{"localhost:*", "127.0.0.1:*"}
	}

	conn, err := websocket.Accept(w, r, acceptOpts)
	if err != nil {
		rm.Detach(token, att.ConnID)
		return
	}
	conn.SetReadLimit(maxWSReadBytes)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	pongCh := make(chan struct{}, 1)
	writeDone := make(chan struct{})
	go func() {
		defer close(writeDone)
		for {
			select {
			case <-ctx.Done():
				return
			case <-pongCh:
				if !writeWSMessage(ctx, conn, protocol.WSServerMessage{Type: "pong"}) {
					cancel()
					return
				}
			case msg, ok := <-att.Outbound:
				if !ok {
					_ = conn.Close(websocket.StatusNormalClosure, "session replaced or expired")
					cancel()
					return
				}
				if !writeWSMessage(ctx, conn, msg) {
					cancel()
					return
				}
			}
		}
	}()

	pingDone := make(chan struct{})
	go func() {
		defer close(pingDone)
		ticker := time.NewTicker(wsPingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				pctx, pcancel := context.WithTimeout(ctx, wsPingTimeout)
				err := conn.Ping(pctx)
				pcancel()
				if err != nil {
					cancel()
					return
				}
			}
		}
	}()

	for {
		var msg protocol.WSClientMessage
		if err := wsjson.Read(ctx, conn, &msg); err != nil {
			break
		}
		switch msg.Type {
		case "play":
			if msg.Point != nil {
				_ = rm.Play(token, *msg.Point)
			}
		case "pass":
			_ = rm.Pass(token)
		case "resign":
			_ = rm.Resign(token)
		case "rematch":
			_ = rm.Rematch(token)
		case "ping":
			select {
			case pongCh <- struct{}{}:
			default:
			}
		}
	}

	cancel()
	rm.Detach(token, att.ConnID)
	<-writeDone
	<-pingDone
	_ = conn.Close(websocket.StatusNormalClosure, "")
}

func writeWSMessage(parent context.Context, conn *websocket.Conn, msg protocol.WSServerMessage) bool {
	wctx, cancel := context.WithTimeout(parent, wsWriteTimeout)
	defer cancel()
	return wsjson.Write(wctx, conn, msg) == nil
}

func newSPAHandler(staticDir string) http.Handler {
	cleanRoot := filepath.Clean(staticDir)
	fs := http.FileServer(http.Dir(cleanRoot))
	indexPath := filepath.Join(cleanRoot, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/ws/") {
			http.NotFound(w, r)
			return
		}

		rel := strings.TrimPrefix(filepath.Clean("/"+r.URL.Path), string(filepath.Separator))
		candidate := filepath.Join(cleanRoot, rel)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			if strings.HasPrefix(r.URL.Path, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else if strings.HasSuffix(r.URL.Path, ".html") {
				w.Header().Set("Cache-Control", "no-cache")
			}
			if !strings.HasSuffix(candidate, ".gz") && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				gzPath := candidate + ".gz"
				if gzInfo, gzErr := os.Stat(gzPath); gzErr == nil && !gzInfo.IsDir() {
					if ct := mime.TypeByExtension(filepath.Ext(candidate)); ct != "" {
						w.Header().Set("Content-Type", ct)
					}
					w.Header().Set("Content-Encoding", "gzip")
					w.Header().Add("Vary", "Accept-Encoding")
					http.ServeFile(w, r, gzPath)
					return
				}
			}
			fs.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, indexPath)
	})
}

func resolveListenAddr(shichoAddr, port string) string {
	if addr := strings.TrimSpace(shichoAddr); addr != "" {
		return addr
	}
	if p := strings.TrimSpace(port); p != "" {
		if strings.HasPrefix(p, ":") {
			return p
		}
		return ":" + p
	}
	return ":8080"
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
