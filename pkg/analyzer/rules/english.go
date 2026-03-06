package rules

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// EnglishOnlyRule checks that the log message contains only ASCII (English) letters.
type EnglishOnlyRule struct{}

func (r *EnglishOnlyRule) Name() string { return "english-only" }

func (r *EnglishOnlyRule) Check(info MessageInfo) []analysis.Diagnostic {
	var firstNonASCII rune
	var sb strings.Builder

	for _, ch := range info.Value {
		if unicode.IsLetter(ch) && !isASCIILetter(ch) {
			if firstNonASCII == 0 {
				firstNonASCII = ch
			}
			continue
		}
		sb.WriteRune(ch)
	}

	if firstNonASCII == 0 {
		return nil
	}

	diag := analysis.Diagnostic{
		Pos:     info.Pos,
		End:     info.End,
		Message: fmt.Sprintf("log message must contain only English characters, found non-ASCII letter: %q", firstNonASCII),
	}

	// Collapse extra whitespace left after removing non-ASCII letters.
	fixed := strings.Join(strings.Fields(sb.String()), " ")
	if info.Pos.IsValid() && info.End.IsValid() && fixed != "" {
		diag.SuggestedFixes = []analysis.SuggestedFix{
			{
				Message: "remove non-English characters",
				TextEdits: []analysis.TextEdit{
					{
						Pos:     info.Pos,
						End:     info.End,
						NewText: []byte(strconv.Quote(fixed)),
					},
				},
			},
		}
	}

	return []analysis.Diagnostic{diag}
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
