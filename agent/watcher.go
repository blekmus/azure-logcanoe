package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/hpcloud/tail"
)

// Watcher tails a log file, buffers lines, and flushes to the ingester.
type Watcher struct {
	filePath   string
	deviceID   string
	ingester   *Ingester
	checkpoint *CheckpointStore
	flushInterval time.Duration
	maxBytes      int

	mu      sync.Mutex
	buffer  []LogRecord
	bufSize int
}

// NewWatcher creates a new file watcher.
func NewWatcher(filePath, deviceID string, ingester *Ingester, checkpoint *CheckpointStore, flushInterval time.Duration, maxBytes int) *Watcher {
	return &Watcher{
		filePath:      filePath,
		deviceID:      deviceID,
		ingester:      ingester,
		checkpoint:    checkpoint,
		flushInterval: flushInterval,
		maxBytes:      maxBytes,
		buffer:        make([]LogRecord, 0, 256),
	}
}

// Run starts tailing the file. Blocks until ctx is cancelled.
func (w *Watcher) Run(ctx context.Context) error {
	offset := w.checkpoint.Get(w.filePath)

	t, err := tail.TailFile(w.filePath, tail.Config{
		Follow:    true,
		ReOpen:    true,
		MustExist: false,
		Location:  &tail.SeekInfo{Offset: offset, Whence: 0},
		Logger:    tail.DiscardingLogger,
	})
	if err != nil {
		return err
	}
	defer t.Cleanup()

	ticker := time.NewTicker(w.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.flush(ctx)
			return nil

		case <-ticker.C:
			w.flush(ctx)

		case line, ok := <-t.Lines:
			if !ok {
				w.flush(ctx)
				return nil
			}
			if line.Err != nil {
				log.Printf("[%s] tail error: %v", w.filePath, line.Err)
				continue
			}

			record := LogRecord{
				DeviceID:  w.deviceID,
				LogFile:   w.filePath,
				Timestamp: time.Now().UTC(),
				Message:   line.Text,
			}

			w.mu.Lock()
			w.buffer = append(w.buffer, record)
			w.bufSize += len(line.Text)
			shouldFlush := w.bufSize >= w.maxBytes
			w.mu.Unlock()

			if shouldFlush {
				w.flush(ctx)
			}

			// Update checkpoint with current file offset
			if offset, err := t.Tell(); err == nil {
				if err := w.checkpoint.Set(w.filePath, offset); err != nil {
					log.Printf("[%s] checkpoint update failed: %v", w.filePath, err)
				}
			}
		}
	}
}

func (w *Watcher) flush(ctx context.Context) {
	w.mu.Lock()
	if len(w.buffer) == 0 {
		w.mu.Unlock()
		return
	}
	records := w.buffer
	w.buffer = make([]LogRecord, 0, 256)
	w.bufSize = 0
	w.mu.Unlock()

	log.Printf("[%s] flushing %d lines", w.filePath, len(records))
	if err := w.ingester.IngestLogs(ctx, records); err != nil {
		log.Printf("[%s] flush failed: %v", w.filePath, err)
	}
}
