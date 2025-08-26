package config

import (
	"os"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Exchanges []string `yaml:"exchanges"` 
	Pairs     []string `yaml:"pairs"` 
	Threshold float64  `yaml:"threshold"` 
	Webhook   string   `yaml:"webhook"` 
}

func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	dec := yaml.NewDecoder(f)
	if err := dec.Decode(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
