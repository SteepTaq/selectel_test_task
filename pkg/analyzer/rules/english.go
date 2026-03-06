package rules

import (
	"fmt"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// EnglishOnlyRule checks that the log message contains only ASCII (English) letters.
type EnglishOnlyRule struct{}

func (r *EnglishOnlyRule) Name() string { return "english-only" }

func (r *EnglishOnlyRule) Check(info MessageInfo) []analysis.Diagnostic {
	for _, ch := range info.Value {
		if unicode.IsLetter(ch) && !isASCIILetter(ch) {
			return []analysis.Diagnostic{
				{
					Pos:     info.Pos,
					End:     info.End,
					Message: fmt.Sprintf("log message must contain only English characters, found non-ASCII letter: %q", ch),
				},
			}
		}
	}
	return nil
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}
