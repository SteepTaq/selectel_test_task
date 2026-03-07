package rules

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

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

func (r *SensitiveDataRule) Fix(info MessageInfo) string {
	if info.InConcat {
		return info.Value
	}
	lower := strings.ToLower(info.Value)
	for _, kw := range r.Keywords {
		if hasSensitivePattern(lower, kw) {
			return redactKeywordValue(info.Value, kw)
		}
	}
	for _, pat := range r.Patterns {
		if pat.MatchString(info.Value) {
			result := pat.ReplaceAllString(info.Value, "[REDACTED]")
			if result != info.Value {
				return result
			}
		}
	}
	return info.Value
}

func (r *SensitiveDataRule) diagnostic(info MessageInfo, keyword string) []analysis.Diagnostic {
	return []analysis.Diagnostic{
		{
			Pos:     info.Pos,
			End:     info.End,
			Message: fmt.Sprintf("log message may contain sensitive data, keyword %q detected", keyword),
		},
	}
}

func (r *SensitiveDataRule) patternDiagnostic(info MessageInfo, pat *regexp.Regexp) []analysis.Diagnostic {
	return []analysis.Diagnostic{
		{
			Pos:     info.Pos,
			End:     info.End,
			Message: fmt.Sprintf("log message matches sensitive data pattern %q", pat.String()),
		},
	}
}

func redactKeywordValue(msg, keyword string) string {
	lower := strings.ToLower(msg)
	idx := strings.Index(lower, keyword)
	if idx == -1 {
		return "redacted"
	}
	kwEnd := idx + len(keyword)
	rest := strings.TrimLeft(msg[kwEnd:], " ")
	if len(rest) == 0 || (rest[0] != ':' && rest[0] != '=') {
		return "redacted"
	}
	prefix := msg[:kwEnd]
	if rest[0] == ':' {
		return prefix + ": [REDACTED]"
	}
	return prefix + "=[REDACTED]"
}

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
