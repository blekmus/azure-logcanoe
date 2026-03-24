package main

import (
	"context"
	"log"
	"time"
)

// StartHeartbeat sends periodic heartbeat records to ADX.
// Blocks until ctx is cancelled.
func StartHeartbeat(ctx context.Context, ingester *Ingester, deviceID string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Send an initial heartbeat immediately on startup.
	if err := ingester.IngestHeartbeat(ctx, deviceID); err != nil {
		log.Printf("Initial heartbeat failed: %v", err)
	} else {
		log.Printf("Heartbeat sent for %s", deviceID)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := ingester.IngestHeartbeat(ctx, deviceID); err != nil {
				log.Printf("Heartbeat failed: %v", err)
			} else {
				log.Printf("Heartbeat sent for %s", deviceID)
			}
		}
	}
}
