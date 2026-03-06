package rules

import (
	"go/token"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

// MessageInfo contains the extracted log message metadata needed for rule checks.
type MessageInfo struct {
	Pos      token.Pos
	End      token.Pos
	Value    string // unquoted string content
	InConcat bool   // true when the literal is part of a string concatenation
}

// Rule defines the interface for individual log message checks.
type Rule interface {
	Name() string
	Check(info MessageInfo) []analysis.Diagnostic
}

// RulesConfig controls which rules are active and their settings.
type RulesConfig struct {
	DisabledRules     map[string]bool
	ExtraKeywords     []string
	SensitivePatterns []*regexp.Regexp
}

// DefaultRules returns the standard set of log message rules with default settings.
func DefaultRules() []Rule {
	return BuildRules(RulesConfig{})
}

// BuildRules creates a rule set based on the given configuration.
func BuildRules(cfg RulesConfig) []Rule {
	var result []Rule

	if !cfg.DisabledRules["lowercase-start"] {
		result = append(result, &LowercaseRule{})
	}
	if !cfg.DisabledRules["english-only"] {
		result = append(result, &EnglishOnlyRule{})
	}
	if !cfg.DisabledRules["no-special-chars"] {
		result = append(result, &NoSpecialCharsRule{})
	}
	if !cfg.DisabledRules["no-sensitive-data"] {
		keywords := append([]string{}, DefaultSensitiveKeywords...)
		keywords = append(keywords, cfg.ExtraKeywords...)
		result = append(result, &SensitiveDataRule{
			Keywords: keywords,
			Patterns: cfg.SensitivePatterns,
		})
	}

	return result
}
