package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egefr/loglint/pkg/config"
)

func TestLoadEmpty(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.DisabledRules) != 0 {
		t.Errorf("expected no disabled rules, got %v", cfg.DisabledRules)
	}
}

func TestLoadFile(t *testing.T) {
	content := `{
		"disabled_rules": ["english-only"],
		"extra_keywords": ["my_secret"],
		"sensitive_patterns": ["(?i)x-api-token"]
	}`

	dir := t.TempDir()
	path := filepath.Join(dir, "loglint.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(cfg.DisabledRules) != 1 || cfg.DisabledRules[0] != "english-only" {
		t.Errorf("disabled_rules = %v, want [english-only]", cfg.DisabledRules)
	}
	if len(cfg.ExtraKeywords) != 1 || cfg.ExtraKeywords[0] != "my_secret" {
		t.Errorf("extra_keywords = %v, want [my_secret]", cfg.ExtraKeywords)
	}
	if len(cfg.SensitivePatterns) != 1 {
		t.Errorf("sensitive_patterns = %v, want 1 pattern", cfg.SensitivePatterns)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := config.Load("/nonexistent/path.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte("{invalid"), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	_, err := config.Load(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestIsDisabled(t *testing.T) {
	cfg := &config.Config{
		DisabledRules: []string{"english-only", "no-special-chars"},
	}

	tests := []struct {
		rule string
		want bool
	}{
		{"english-only", true},
		{"no-special-chars", true},
		{"lowercase-start", false},
		{"no-sensitive-data", false},
	}

	for _, tt := range tests {
		if got := cfg.IsDisabled(tt.rule); got != tt.want {
			t.Errorf("IsDisabled(%q) = %v, want %v", tt.rule, got, tt.want)
		}
	}
}

func TestMerge(t *testing.T) {
	a := &config.Config{
		DisabledRules: []string{"rule-a"},
		ExtraKeywords: []string{"kw-a"},
	}
	b := &config.Config{
		DisabledRules:     []string{"rule-b"},
		ExtraKeywords:     []string{"kw-b"},
		SensitivePatterns: []string{"pat-b"},
	}

	a.Merge(b)

	if len(a.DisabledRules) != 2 {
		t.Errorf("DisabledRules = %v, want 2 items", a.DisabledRules)
	}
	if len(a.ExtraKeywords) != 2 {
		t.Errorf("ExtraKeywords = %v, want 2 items", a.ExtraKeywords)
	}
	if len(a.SensitivePatterns) != 1 {
		t.Errorf("SensitivePatterns = %v, want 1 item", a.SensitivePatterns)
	}
}
