package rules

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

type EnglishOnlyRule struct{}

func (r *EnglishOnlyRule) Name() string { return "english-only" }

func (r *EnglishOnlyRule) Check(info MessageInfo) []analysis.Diagnostic {
	var firstNonASCII rune
	for _, ch := range info.Value {
		if unicode.IsLetter(ch) && !isASCIILetter(ch) {
			firstNonASCII = ch
			break
		}
	}
	if firstNonASCII == 0 {
		return nil
	}
	return []analysis.Diagnostic{
		{
			Pos:     info.Pos,
			End:     info.End,
			Message: fmt.Sprintf("log message must contain only English characters, found non-ASCII letter: %q", firstNonASCII),
		},
	}
}

func (r *EnglishOnlyRule) Fix(info MessageInfo) string {
	var sb strings.Builder
	changed := false
	for _, ch := range info.Value {
		if unicode.IsLetter(ch) && !isASCIILetter(ch) {
			changed = true
			continue
		}
		sb.WriteRune(ch)
	}
	if !changed {
		return info.Value
	}
	fixed := strings.Join(strings.Fields(sb.String()), " ")
	if fixed == "" {
		return info.Value
	}
	return fixed
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
