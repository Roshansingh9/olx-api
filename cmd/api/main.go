package main

import (
	"log"
	"net/http"
	"olx-api/internal/config"
	"olx-api/internal/handlers"
	"time"
)

func main() {

	cfg := config.MustLoad()

	// Create router
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /healthz", handlers.Health)

	// Configure HTTP server
	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 100 * time.Second,
		IdleTimeout:  5 * time.Minute,
	}

	log.Printf("Server starting on port %s", cfg.Port)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
