package main

import (
	"errors"
	"gps-tracker-backend/internal/handlers"
	"gps-tracker-backend/internal/realtime"
	"gps-tracker-backend/internal/store"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	dataStore := store.New()
	hub := realtime.NewHub()
	mux := http.NewServeMux()

	handlers.Register(mux, dataStore, hub)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("GPS tracker backend listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server failed: %v", err)
	}
}
