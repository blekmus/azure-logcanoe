package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// CheckpointStore persists per-file byte offsets to a JSON file on disk.
// Writes are atomic (write to temp, then rename) to prevent corruption.
type CheckpointStore struct {
	mu       sync.Mutex
	filepath string
	offsets  map[string]int64
}

// NewCheckpointStore loads existing checkpoints or creates a new store.
func NewCheckpointStore(path string) (*CheckpointStore, error) {
	cs := &CheckpointStore{
		filepath: path,
		offsets:  make(map[string]int64),
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cs, nil
		}
		return nil, fmt.Errorf("reading checkpoint file: %w", err)
	}

	if err := json.Unmarshal(data, &cs.offsets); err != nil {
		return nil, fmt.Errorf("parsing checkpoint file: %w", err)
	}

	return cs, nil
}

// Get returns the last saved offset for a file path.
func (cs *CheckpointStore) Get(file string) int64 {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	return cs.offsets[file]
}

// Set updates the offset for a file and persists to disk.
func (cs *CheckpointStore) Set(file string, offset int64) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	cs.offsets[file] = offset
	return cs.persist()
}

func (cs *CheckpointStore) persist() error {
	data, err := json.MarshalIndent(cs.offsets, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling checkpoints: %w", err)
	}

	dir := filepath.Dir(cs.filepath)
	tmp, err := os.CreateTemp(dir, "checkpoint-*.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("writing temp file: %w", err)
	}

	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("closing temp file: %w", err)
	}

	if err := os.Rename(tmpName, cs.filepath); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("renaming checkpoint file: %w", err)
	}

	return nil
}
