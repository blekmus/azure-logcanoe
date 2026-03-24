package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the agent configuration file.
type Config struct {
	DeviceID               string   `yaml:"device_id"`
	LogFiles               []string `yaml:"log_files"`
	ADXEndpoint            string   `yaml:"adx_endpoint"`
	ADXDatabase            string   `yaml:"adx_database"`
	ClientID               string   `yaml:"client_id"`
	ClientSecret           string   `yaml:"client_secret"`
	TenantID               string   `yaml:"tenant_id"`
	CheckpointPath         string   `yaml:"checkpoint_path"`
	HeartbeatIntervalSecs  int      `yaml:"heartbeat_interval_seconds"`
	BufferFlushIntervalSecs int     `yaml:"buffer_flush_interval_seconds"`
	BufferMaxBytes         int      `yaml:"buffer_max_bytes"`
}

// LoadConfig reads and parses a YAML config file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file %s: %w", path, err)
	}

	cfg := &Config{
		// Defaults
		CheckpointPath:          "/var/lib/logcanoe/checkpoints.json",
		HeartbeatIntervalSecs:   60,
		BufferFlushIntervalSecs: 5,
		BufferMaxBytes:          65536, // 64KB
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	if cfg.DeviceID == "" {
		return nil, fmt.Errorf("device_id is required in config")
	}
	if len(cfg.LogFiles) == 0 {
		return nil, fmt.Errorf("at least one log_files entry is required")
	}
	if cfg.ADXEndpoint == "" {
		return nil, fmt.Errorf("adx_endpoint is required in config")
	}
	if cfg.ADXDatabase == "" {
		return nil, fmt.Errorf("adx_database is required in config")
	}
	if cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.TenantID == "" {
		return nil, fmt.Errorf("client_id, client_secret, and tenant_id are required")
	}

	return cfg, nil
}
