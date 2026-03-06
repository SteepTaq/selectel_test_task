package rules

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// DefaultSensitiveKeywords is the built-in list of keywords that indicate
// potentially sensitive data in log messages.
var DefaultSensitiveKeywords = []string{
	"password", "passwd", "pwd",
	"secret",
	"token",
	"api_key", "apikey",
	"credential", "credentials",
	"private_key",
	"access_key",
	"auth_token",
	"bearer",
	"ssn",
	"credit_card", "creditcard",
}

// SensitiveDataRule checks that the log message does not contain
// potentially sensitive data, identified by keywords or regex patterns.
type SensitiveDataRule struct {
	Keywords []string
	Patterns []*regexp.Regexp
}

func (r *SensitiveDataRule) Name() string { return "no-sensitive-data" }

func (r *SensitiveDataRule) Check(info MessageInfo) []analysis.Diagnostic {
	lower := strings.ToLower(info.Value)

	for _, kw := range r.Keywords {
		if info.InConcat {
			if containsWord(lower, kw) {
				return r.diagnostic(info, kw)
			}
		} else {
			if hasSensitivePattern(lower, kw) {
				return r.diagnostic(info, kw)
			}
		}
	}

	for _, pat := range r.Patterns {
		if pat.MatchString(info.Value) {
			return r.patternDiagnostic(info, pat)
		}
	}

	return nil
}

func (r *SensitiveDataRule) diagnostic(info MessageInfo, keyword string) []analysis.Diagnostic {
	diag := analysis.Diagnostic{
		Pos:     info.Pos,
		End:     info.End,
		Message: fmt.Sprintf("log message may contain sensitive data, keyword %q detected", keyword),
	}
	r.addRedactFix(&diag, info)
	return []analysis.Diagnostic{diag}
}

func (r *SensitiveDataRule) patternDiagnostic(info MessageInfo, pat *regexp.Regexp) []analysis.Diagnostic {
	diag := analysis.Diagnostic{
		Pos:     info.Pos,
		End:     info.End,
		Message: fmt.Sprintf("log message matches sensitive data pattern %q", pat.String()),
	}
	r.addRedactFix(&diag, info)
	return []analysis.Diagnostic{diag}
}

// addRedactFix attaches a SuggestedFix that replaces the literal with "redacted".
// Only applied to standalone literals (not parts of a concatenation) because
// in concat the fix would leave dangling + operands.
func (r *SensitiveDataRule) addRedactFix(diag *analysis.Diagnostic, info MessageInfo) {
	if info.InConcat || !info.Pos.IsValid() || !info.End.IsValid() {
		return
	}
	diag.SuggestedFixes = []analysis.SuggestedFix{
		{
			Message: "replace message with redacted placeholder",
			TextEdits: []analysis.TextEdit{
				{
					Pos:     info.Pos,
					End:     info.End,
					NewText: []byte(`"redacted"`),
				},
			},
		},
	}
}

// hasSensitivePattern checks for "keyword:" or "keyword=" patterns, which
// suggest a value is being logged alongside the keyword.
func hasSensitivePattern(msg, keyword string) bool {
	idx := 0
	for {
		i := strings.Index(msg[idx:], keyword)
		if i == -1 {
			return false
		}
		pos := idx + i + len(keyword)
		if pos < len(msg) {
			rest := strings.TrimLeft(msg[pos:], " ")
			if len(rest) > 0 && (rest[0] == ':' || rest[0] == '=') {
				return true
			}
		}
		idx = idx + i + 1
	}
}

// containsWord checks that the keyword appears as a standalone word,
// not as a substring of a larger identifier.
func containsWord(msg, keyword string) bool {
	idx := 0
	for {
		i := strings.Index(msg[idx:], keyword)
		if i == -1 {
			return false
		}
		start := idx + i
		end := start + len(keyword)

		startOK := start == 0 || !isWordChar(rune(msg[start-1]))
		endOK := end == len(msg) || !isWordChar(rune(msg[end]))

		if startOK && endOK {
			return true
		}
		idx = start + 1
	}
}

func isWordChar(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') || r == '_'
}
