package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackdimarco/shicho/internal/room"
)

func main() {
	addr := resolveListenAddr(os.Getenv("SHICHO_ADDR"), os.Getenv("PORT"))

	var allowedOrigins []string
	if raw := strings.TrimSpace(os.Getenv("SHICHO_ALLOWED_ORIGINS")); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if p := strings.TrimSpace(part); p != "" {
				allowedOrigins = append(allowedOrigins, p)
			}
		}
	}

	mgr := room.NewManager(room.Options{})
	defer mgr.Close()

	srv := &http.Server{
		Addr:              addr,
		Handler:           newHandler(mgr, serverConfig{StaticDir: os.Getenv("SHICHO_STATIC_DIR"), AllowedOrigins: allowedOrigins}),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	log.Printf("shicho server listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
