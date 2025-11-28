package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"goyyai/backend/config"
	"goyyai/backend/models"
	"goyyai/backend/server"
)

// main wires together configuration and the HTTP server.
func main() {
	cfg := config.Load()

	// Kick off background model downloads (HF / local cache) so that the first
	// real request has a good chance of hitting warm models, without blocking
	// server startup.
	models.StartBackgroundDownloads(cfg)

	s, err := server.New(cfg)
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}

	// Run server in background so we can handle graceful shutdown.
	go func() {
		if err := s.Start(); err != nil && err != context.Canceled {
			log.Printf("server exited: %v", err)
		}
	}()

	// Wait for termination signal.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.Shutdown(ctx); err != nil {
		log.Printf("error during shutdown: %v", err)
	}
}
