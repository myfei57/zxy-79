package config

import (
	"encoding/json"
	"errors"
	"os"
)

type Config struct {
	ListenAddr       string  `json:"listen_addr"`
	DataDir          string  `json:"data_dir"`
	TankVolume       float64 `json:"tank_volume"`
	MethaneThreshold float64 `json:"methane_threshold"`
	FeedRate         float64 `json:"feed_rate"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	cfg.ApplyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.ListenAddr == "" {
		return errors.New("listen_addr is required")
	}
	if c.DataDir == "" {
		return errors.New("data_dir is required")
	}
	if c.TankVolume <= 0 {
		return errors.New("tank_volume must be positive")
	}
	if c.MethaneThreshold <= 0 || c.MethaneThreshold >= 1 {
		return errors.New("methane_threshold must be between 0 and 1")
	}
	return nil
}
