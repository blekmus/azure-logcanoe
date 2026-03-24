package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[logcanoe-backend] ")

	ctx := context.Background()

	app, err := NewApp(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize app: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/logs", app.LogsHandler)
	mux.HandleFunc("/api/devices", app.DevicesHandler)
	mux.HandleFunc("/api/negotiate", app.NegotiateHandler)
	mux.HandleFunc("/api/broadcast", app.BroadcastHandler)
	mux.HandleFunc("/api/health", app.HealthHandler)

	port := os.Getenv("FUNCTIONS_CUSTOMHANDLER_PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
