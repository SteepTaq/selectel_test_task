package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DisabledRules     []string `json:"disabled_rules"`
	ExtraKeywords     []string `json:"extra_keywords"`
	SensitivePatterns []string `json:"sensitive_patterns"`
}

func Load(path string) (*Config, error) {
	if path == "" {
		return &Config{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Merge(other *Config) {
	if other == nil {
		return
	}
	c.DisabledRules = append(c.DisabledRules, other.DisabledRules...)
	c.ExtraKeywords = append(c.ExtraKeywords, other.ExtraKeywords...)
	c.SensitivePatterns = append(c.SensitivePatterns, other.SensitivePatterns...)
}
