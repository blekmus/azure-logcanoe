package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// version is injected at build time via ldflags.
var version = "dev"

func main() {
	configPath := flag.String("config", "/etc/logcanoe/config.yaml", "Path to config file")
	showVersion := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("logcanoe-agent %s\n", version)
		os.Exit(0)
	}

	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[logcanoe-agent] ")
	log.Printf("Starting logcanoe-agent %s", version)

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Device: %s, Watching %d file(s)", cfg.DeviceID, len(cfg.LogFiles))

	// Initialize checkpoint store
	checkpoint, err := NewCheckpointStore(cfg.CheckpointPath)
	if err != nil {
		log.Fatalf("Failed to load checkpoints: %v", err)
	}

	// Initialize ADX ingester
	ingester, err := NewIngester(
		cfg.ADXEndpoint,
		cfg.ADXDatabase,
		cfg.ClientID,
		cfg.ClientSecret,
		cfg.TenantID,
	)
	if err != nil {
		log.Fatalf("Failed to create ingester: %v", err)
	}

	// Context with graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("Received signal %v, shutting down...", sig)
		cancel()
	}()

	var wg sync.WaitGroup

	// Start heartbeat goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		StartHeartbeat(ctx, ingester, cfg.DeviceID,
			time.Duration(cfg.HeartbeatIntervalSecs)*time.Second)
	}()

	// Start retry goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		retryTicker := time.NewTicker(30 * time.Second)
		defer retryTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-retryTicker.C:
				ingester.RetryPending(ctx)
			}
		}
	}()

	// Start a watcher for each log file
	for _, logFile := range cfg.LogFiles {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			w := NewWatcher(
				path,
				cfg.DeviceID,
				ingester,
				checkpoint,
				time.Duration(cfg.BufferFlushIntervalSecs)*time.Second,
				cfg.BufferMaxBytes,
			)
			if err := w.Run(ctx); err != nil {
				log.Printf("Watcher for %s exited with error: %v", path, err)
			}
		}(logFile)
	}

	wg.Wait()
	log.Println("Agent shutdown complete")
}
