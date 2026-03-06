package rules

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// NoSpecialCharsRule checks that the log message does not contain
// special characters or emoji.
type NoSpecialCharsRule struct{}

func (r *NoSpecialCharsRule) Name() string { return "no-special-chars" }

func (r *NoSpecialCharsRule) Check(info MessageInfo) []analysis.Diagnostic {
	var found []rune
	var cleaned strings.Builder

	for _, ch := range info.Value {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || isAllowedPunctuation(ch) {
			cleaned.WriteRune(ch)
			continue
		}
		found = append(found, ch)
	}

	if len(found) == 0 {
		return nil
	}

	chars := make([]string, len(found))
	for i, ch := range found {
		chars[i] = fmt.Sprintf("%q", ch)
	}

	diag := analysis.Diagnostic{
		Pos:     info.Pos,
		End:     info.End,
		Message: fmt.Sprintf("log message must not contain special characters or emoji, found: %s", strings.Join(chars, ", ")),
	}

	if info.Pos.IsValid() && info.End.IsValid() {
		diag.SuggestedFixes = []analysis.SuggestedFix{
			{
				Message: "remove special characters",
				TextEdits: []analysis.TextEdit{
					{
						Pos:     info.Pos,
						End:     info.End,
						NewText: []byte(strconv.Quote(cleaned.String())),
					},
				},
			},
		}
	}

	return []analysis.Diagnostic{diag}
}

func isAllowedPunctuation(r rune) bool {
	switch r {
	case ' ', '.', ',', ':', ';', '-', '_', '\'', '"', '/', '(', ')':
		return true
	}
	return false
}
