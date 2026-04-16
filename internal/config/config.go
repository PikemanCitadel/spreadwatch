package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type ExchangeConfig struct {
	Name    string `yaml:"name"` 
	ApiKey  string `yaml:"api_key"` 
	Secret  string `yaml:"secret"` 
}

type Config struct {
	Exchanges []ExchangeConfig `yaml:"exchanges"` 
	Symbols   []string         `yaml:"symbols"` 
	Threshold float64          `yaml:"threshold"` 
	Webhook   string           `yaml:"webhook"` 
	Interval  int              `yaml:"interval_ms"` // throttle ms
}

// Load pulls config from yaml and does a quick sanity check
func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, err
	}

	if cfg.Threshold <= 0 {
		return nil, fmt.Errorf("threshold must be positive, got %f", cfg.Threshold)
	}

	if len(cfg.Exchanges) < 2 {
		// don't see a point comparing prices on one exchange
		return nil, fmt.Errorf("need at least 2 exchanges")
	}

	return &cfg, nil
}
