package rules

import (
	"strconv"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

// LowercaseRule checks that the log message starts with a lowercase letter.
type LowercaseRule struct{}

func (r *LowercaseRule) Name() string { return "lowercase-start" }

func (r *LowercaseRule) Check(info MessageInfo) []analysis.Diagnostic {
	if len(info.Value) == 0 {
		return nil
	}

	first, size := utf8.DecodeRuneInString(info.Value)
	if first == utf8.RuneError || !unicode.IsUpper(first) {
		return nil
	}

	fixed := string(unicode.ToLower(first)) + info.Value[size:]

	return []analysis.Diagnostic{
		{
			Pos:     info.Pos,
			End:     info.End,
			Message: "log message should start with a lowercase letter",
			SuggestedFixes: []analysis.SuggestedFix{
				{
					Message: "lowercase the first letter",
					TextEdits: []analysis.TextEdit{
						{
							Pos:     info.Pos,
							End:     info.End,
							NewText: []byte(strconv.Quote(fixed)),
						},
					},
				},
			},
		},
	}
}
