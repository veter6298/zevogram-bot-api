// Command zevogram-bot-api runs the standalone ZevoGram Bot API service.
//
// It exposes the full Bot API surface on its own listener and forwards calls
// to the canonical ZevoGram gateway (the embedded gateway inside telesrv).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"zevogram-bot-api/internal/gateway"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	listen := env("ZEVO_BOT_API_LISTEN", ":2403")
	upstream := env("ZEVO_BOT_API_UPSTREAM", "http://127.0.0.1:2402")

	handler, err := gateway.Handler(upstream)
	if err != nil {
		log.Fatalf("invalid upstream %q: %v", upstream, err)
	}
	server := &http.Server{
		Addr:              listen,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()

	log.Printf("ZevoGram Bot API service listening on %s, upstream %s", listen, upstream)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(fmt.Errorf("serve: %w", err))
	}
}
