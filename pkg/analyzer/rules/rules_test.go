package rules_test

import (
	"go/token"
	"regexp"
	"strconv"
	"testing"

	"github.com/egefr/loglint/pkg/analyzer/rules"
)

// validPos returns a MessageInfo with non-zero Pos/End so SuggestedFixes are generated.
func msgWithPos(value string) rules.MessageInfo {
	return rules.MessageInfo{
		Pos:   token.Pos(10),
		End:   token.Pos(10 + len(strconv.Quote(value))),
		Value: value,
	}
}

func TestLowercaseRule(t *testing.T) {
	rule := &rules.LowercaseRule{}

	tests := []struct {
		name    string
		value   string
		wantMsg bool
	}{
		{"uppercase start", "Starting server on port 8080", true},
		{"lowercase start", "starting server on port 8080", false},
		{"empty string", "", false},
		{"digit start", "8080 is the port", false},
		{"cyrillic uppercase", "\u0417\u0430\u043f\u0443\u0441\u043a \u0441\u0435\u0440\u0432\u0435\u0440\u0430", true},
		{"single uppercase", "A", true},
		{"single lowercase", "a", false},
		{"uppercase after space", "server Started", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := rules.MessageInfo{Value: tt.value}
			diags := rule.Check(info)
			if tt.wantMsg && len(diags) == 0 {
				t.Errorf("expected diagnostic for %q, got none", tt.value)
			}
			if !tt.wantMsg && len(diags) > 0 {
				t.Errorf("unexpected diagnostic for %q: %s", tt.value, diags[0].Message)
			}
		})
	}
}

func TestEnglishOnlyRule(t *testing.T) {
	rule := &rules.EnglishOnlyRule{}

	tests := []struct {
		name    string
		value   string
		wantMsg bool
	}{
		{"english only", "starting server on port 8080", false},
		{"russian text", "\u0437\u0430\u043f\u0443\u0441\u043a \u0441\u0435\u0440\u0432\u0435\u0440\u0430", true},
		{"mixed english and russian", "starting \u0441\u0435\u0440\u0432\u0435\u0440\u0430", true},
		{"chinese characters", "\u670d\u52a1\u5668\u542f\u52a8", true},
		{"empty string", "", false},
		{"only digits and punctuation", "12345: ok", false},
		{"german umlaut", "f\u00fcr den server", true},
		{"accented french", "d\u00e9marrage du serveur", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := rules.MessageInfo{Value: tt.value}
			diags := rule.Check(info)
			if tt.wantMsg && len(diags) == 0 {
				t.Errorf("expected diagnostic for %q, got none", tt.value)
			}
			if !tt.wantMsg && len(diags) > 0 {
				t.Errorf("unexpected diagnostic for %q: %s", tt.value, diags[0].Message)
			}
		})
	}
}

func TestNoSpecialCharsRule(t *testing.T) {
	rule := &rules.NoSpecialCharsRule{}

	tests := []struct {
		name    string
		value   string
		wantMsg bool
	}{
		{"clean message", "server started", false},
		{"with exclamation", "server started!", true},
		{"with emoji", "server started \U0001f680", true},
		{"with triple exclamation", "connection failed!!!", true},
		{"with question mark", "what happened?", true},
		{"allowed punctuation", "key: value, items (3) - ok", false},
		{"with at sign", "user@host connected", true},
		{"with hash", "processing #123", true},
		{"with dollar", "price is $100", true},
		{"empty string", "", false},
		{"with path", "loading /etc/config.yaml", false},
		{"with underscore", "user_id processed", false},
		{"with colon and dash", "http: connection - closed", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := rules.MessageInfo{Value: tt.value}
			diags := rule.Check(info)
			if tt.wantMsg && len(diags) == 0 {
				t.Errorf("expected diagnostic for %q, got none", tt.value)
			}
			if !tt.wantMsg && len(diags) > 0 {
				t.Errorf("unexpected diagnostic for %q: %s", tt.value, diags[0].Message)
			}
		})
	}
}

func TestSensitiveDataRule(t *testing.T) {
	rule := &rules.SensitiveDataRule{Keywords: rules.DefaultSensitiveKeywords}

	tests := []struct {
		name     string
		value    string
		inConcat bool
		wantMsg  bool
	}{
		{"no sensitive data", "user authenticated successfully", false, false},
		{"password with colon", "password: secret123", false, true},
		{"password with equals", "password=secret123", false, true},
		{"api_key with colon", "api_key: abc", false, true},
		{"token validated (safe)", "token validated", false, false},
		{"token with colon", "token: abc123", false, true},
		{"concat with password keyword", "user password: ", true, true},
		{"concat with token keyword", "token: ", true, true},
		{"concat safe word", "user authenticated", true, false},
		{"keyword in larger word", "authentication successful", true, false},
		{"empty string", "", false, false},
		{"keyword with spaces before colon", "password : value", false, true},
		{"bearer with colon", "bearer: xyz", false, true},
		{"secret equals", "secret=mysecret", false, true},
		{"credentials with colon", "credentials: user/pass", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := rules.MessageInfo{
				Value:    tt.value,
				InConcat: tt.inConcat,
			}
			diags := rule.Check(info)
			if tt.wantMsg && len(diags) == 0 {
				t.Errorf("expected diagnostic for %q (inConcat=%v), got none", tt.value, tt.inConcat)
			}
			if !tt.wantMsg && len(diags) > 0 {
				t.Errorf("unexpected diagnostic for %q (inConcat=%v): %s", tt.value, tt.inConcat, diags[0].Message)
			}
		})
	}
}

func TestSensitiveDataRule_CustomPatterns(t *testing.T) {
	pat := regexp.MustCompile(`(?i)x-api-token`)
	rule := &rules.SensitiveDataRule{
		Keywords: nil,
		Patterns: []*regexp.Regexp{pat},
	}

	tests := []struct {
		name    string
		value   string
		wantMsg bool
	}{
		{"matches custom pattern", "x-api-token header sent", true},
		{"matches case insensitive", "X-API-TOKEN present", true},
		{"no match", "request completed", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := rules.MessageInfo{Value: tt.value}
			diags := rule.Check(info)
			if tt.wantMsg && len(diags) == 0 {
				t.Errorf("expected diagnostic for %q, got none", tt.value)
			}
			if !tt.wantMsg && len(diags) > 0 {
				t.Errorf("unexpected diagnostic for %q: %s", tt.value, diags[0].Message)
			}
		})
	}
}

func TestBuildRules_DisabledRules(t *testing.T) {
	cfg := rules.RulesConfig{
		DisabledRules: map[string]bool{
			"english-only":    true,
			"no-special-chars": true,
		},
	}

	active := rules.BuildRules(cfg)

	names := make(map[string]bool)
	for _, r := range active {
		names[r.Name()] = true
	}

	if !names["lowercase-start"] {
		t.Error("lowercase-start should be active")
	}
	if names["english-only"] {
		t.Error("english-only should be disabled")
	}
	if names["no-special-chars"] {
		t.Error("no-special-chars should be disabled")
	}
	if !names["no-sensitive-data"] {
		t.Error("no-sensitive-data should be active")
	}
}

func TestLowercaseRule_SuggestedFix(t *testing.T) {
	rule := &rules.LowercaseRule{}

	diags := rule.Check(msgWithPos("Starting server"))
	if len(diags) == 0 {
		t.Fatal("expected diagnostic")
	}
	if len(diags[0].SuggestedFixes) == 0 {
		t.Fatal("expected SuggestedFix")
	}
	want := strconv.Quote("starting server")
	got := string(diags[0].SuggestedFixes[0].TextEdits[0].NewText)
	if got != want {
		t.Errorf("fix NewText = %q, want %q", got, want)
	}
}

func TestNoSpecialCharsRule_SuggestedFix(t *testing.T) {
	rule := &rules.NoSpecialCharsRule{}

	diags := rule.Check(msgWithPos("server started!"))
	if len(diags) == 0 {
		t.Fatal("expected diagnostic")
	}
	if len(diags[0].SuggestedFixes) == 0 {
		t.Fatal("expected SuggestedFix")
	}
	want := strconv.Quote("server started")
	got := string(diags[0].SuggestedFixes[0].TextEdits[0].NewText)
	if got != want {
		t.Errorf("fix NewText = %q, want %q", got, want)
	}
}

func TestEnglishOnlyRule_SuggestedFix(t *testing.T) {
	rule := &rules.EnglishOnlyRule{}

	tests := []struct {
		name      string
		value     string
		wantFix   bool
		wantFixed string
	}{
		{"mixed removes non-ascii", "server запуск started", true, "server started"},
		{"trailing space cleaned", "запуск server", true, "server"},
		{"only non-ascii no fix", "запуск", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := rule.Check(msgWithPos(tt.value))
			if len(diags) == 0 {
				t.Fatal("expected diagnostic")
			}
			if tt.wantFix {
				if len(diags[0].SuggestedFixes) == 0 {
					t.Fatal("expected SuggestedFix, got none")
				}
				want := strconv.Quote(tt.wantFixed)
				got := string(diags[0].SuggestedFixes[0].TextEdits[0].NewText)
				if got != want {
					t.Errorf("fix NewText = %q, want %q", got, want)
				}
			} else {
				if len(diags[0].SuggestedFixes) != 0 {
					t.Error("expected no SuggestedFix when result would be empty")
				}
			}
		})
	}
}

func TestSensitiveDataRule_SuggestedFix(t *testing.T) {
	rule := &rules.SensitiveDataRule{Keywords: rules.DefaultSensitiveKeywords}

	t.Run("standalone literal gets redacted fix", func(t *testing.T) {
		info := msgWithPos("password: secret123")
		diags := rule.Check(info)
		if len(diags) == 0 {
			t.Fatal("expected diagnostic")
		}
		if len(diags[0].SuggestedFixes) == 0 {
			t.Fatal("expected SuggestedFix")
		}
		want := `"redacted"`
		got := string(diags[0].SuggestedFixes[0].TextEdits[0].NewText)
		if got != want {
			t.Errorf("fix NewText = %q, want %q", got, want)
		}
	})

	t.Run("concat literal gets no fix", func(t *testing.T) {
		info := rules.MessageInfo{
			Pos:      token.Pos(10),
			End:      token.Pos(25),
			Value:    "user password: ",
			InConcat: true,
		}
		diags := rule.Check(info)
		if len(diags) == 0 {
			t.Fatal("expected diagnostic")
		}
		if len(diags[0].SuggestedFixes) != 0 {
			t.Error("concat literal should not get SuggestedFix")
		}
	})
}

func TestBuildRules_ExtraKeywords(t *testing.T) {
	cfg := rules.RulesConfig{
		ExtraKeywords: []string{"my_secret"},
	}

	active := rules.BuildRules(cfg)

	var sensitiveRule rules.Rule
	for _, r := range active {
		if r.Name() == "no-sensitive-data" {
			sensitiveRule = r
			break
		}
	}
	if sensitiveRule == nil {
		t.Fatal("no-sensitive-data rule not found")
	}

	info := rules.MessageInfo{Value: "my_secret: value123"}
	diags := sensitiveRule.Check(info)
	if len(diags) == 0 {
		t.Error("expected diagnostic for extra keyword 'my_secret', got none")
	}
}
