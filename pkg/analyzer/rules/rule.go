package rules

import (
	"go/token"

	"golang.org/x/tools/go/analysis"
)

// MessageInfo contains the extracted log message metadata needed for rule checks.
type MessageInfo struct {
	Pos        token.Pos
	End        token.Pos
	Value      string // unquoted string content
	RawLiteral string // original literal including quotes
	InConcat   bool   // true when the literal is part of a string concatenation
}

// Rule defines the interface for individual log message checks.
type Rule interface {
	Name() string
	Check(info MessageInfo) []analysis.Diagnostic
}

// DefaultRules returns the standard set of log message rules.
func DefaultRules() []Rule {
	return []Rule{
		&LowercaseRule{},
		&EnglishOnlyRule{},
		&NoSpecialCharsRule{},
		&SensitiveDataRule{Keywords: DefaultSensitiveKeywords},
	}
}
