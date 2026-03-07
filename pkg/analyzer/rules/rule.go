package rules

import (
	"go/token"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

type MessageInfo struct {
	Pos      token.Pos
	End      token.Pos
	Value    string
	InConcat bool
}

type Rule interface {
	Name() string
	Check(info MessageInfo) []analysis.Diagnostic
	Fix(info MessageInfo) string
}

type RulesConfig struct {
	DisabledRules     map[string]bool
	ExtraKeywords     []string
	SensitivePatterns []*regexp.Regexp
}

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
