package rules

import (
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

type LowercaseRule struct{}

func (r *LowercaseRule) Name() string { return "lowercase-start" }

func (r *LowercaseRule) Check(info MessageInfo) []analysis.Diagnostic {
	if len(info.Value) == 0 {
		return nil
	}
	first, _ := utf8.DecodeRuneInString(info.Value)
	if first == utf8.RuneError || !unicode.IsUpper(first) {
		return nil
	}
	return []analysis.Diagnostic{
		{
			Pos:     info.Pos,
			End:     info.End,
			Message: "log message should start with a lowercase letter",
		},
	}
}

func (r *LowercaseRule) Fix(info MessageInfo) string {
	if len(info.Value) == 0 {
		return info.Value
	}
	first, size := utf8.DecodeRuneInString(info.Value)
	if first == utf8.RuneError || !unicode.IsUpper(first) {
		return info.Value
	}
	return string(unicode.ToLower(first)) + info.Value[size:]
}
