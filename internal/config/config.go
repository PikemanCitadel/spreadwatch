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

