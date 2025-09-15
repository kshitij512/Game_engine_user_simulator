package config

import "time"

type Config struct {
	TotalUsers     int           `json:"total_users"`
	MinLatency     time.Duration `json:"min_latency"`
	MaxLatency     time.Duration `json:"max_latency"`
	ActionInterval time.Duration `json:"action_interval"`
}

func DefaultConfig() *Config {
	return &Config{
		TotalUsers:     1000,
		MinLatency:     10 * time.Millisecond,
		MaxLatency:     1000 * time.Millisecond,
		ActionInterval: 100 * time.Millisecond,
	}
}
