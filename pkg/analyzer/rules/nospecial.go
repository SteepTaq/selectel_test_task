package rules

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

type NoSpecialCharsRule struct{}

func (r *NoSpecialCharsRule) Name() string { return "no-special-chars" }

func (r *NoSpecialCharsRule) Check(info MessageInfo) []analysis.Diagnostic {
	var found []rune
	for _, ch := range info.Value {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == ' ' {
			continue
		}
		found = append(found, ch)
	}
	if len(found) == 0 {
		return nil
	}
	return []analysis.Diagnostic{
		{
			Pos:     info.Pos,
			End:     info.End,
			Message: fmt.Sprintf("log message must not contain special characters or emoji, found: %s", fmtRunes(found)),
		},
	}
}

func (r *NoSpecialCharsRule) Fix(info MessageInfo) string {
	var sb strings.Builder
	for _, ch := range info.Value {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == ' ' {
			sb.WriteRune(ch)
		}
	}
	result := strings.Join(strings.Fields(sb.String()), " ")
	if result == "" {
		return info.Value
	}
	return result
}

func fmtRunes(runes []rune) string {
	parts := make([]string, len(runes))
	for i, ch := range runes {
		parts[i] = fmt.Sprintf("%q", ch)
	}
	return strings.Join(parts, ", ")
}
