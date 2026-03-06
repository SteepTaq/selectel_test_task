package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config holds loglint settings that can be loaded from a JSON file
// or populated from analyzer flags.
type Config struct {
	DisabledRules     []string `json:"disabled_rules"`
	ExtraKeywords     []string `json:"extra_keywords"`
	SensitivePatterns []string `json:"sensitive_patterns"`
}

// Load reads and parses a JSON config file.
// Returns an empty Config if path is empty.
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

// IsDisabled reports whether the given rule name is in the disabled list.
func (c *Config) IsDisabled(ruleName string) bool {
	for _, name := range c.DisabledRules {
		if name == ruleName {
			return true
		}
	}
	return false
}

// Merge combines two configs: values from other are appended to c.
func (c *Config) Merge(other *Config) {
	if other == nil {
		return
	}
	c.DisabledRules = append(c.DisabledRules, other.DisabledRules...)
	c.ExtraKeywords = append(c.ExtraKeywords, other.ExtraKeywords...)
	c.SensitivePatterns = append(c.SensitivePatterns, other.SensitivePatterns...)
}
