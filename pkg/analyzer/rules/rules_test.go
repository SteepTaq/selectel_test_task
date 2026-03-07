package rules_test

import (
	"regexp"
	"testing"

	"github.com/SteepTaq/selectel_test_task/pkg/analyzer/rules"
)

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
		{"letters digits spaces", "starting server on port 8080", false},
		{"empty string", "", false},
		{"exclamation", "server started!", true},
		{"emoji", "server started \U0001f680", true},
		{"triple exclamation", "connection failed!!!", true},
		{"question mark", "what happened?", true},
		{"colon", "key: value", true},
		{"dot", "config.yaml loaded", true},
		{"underscore", "user_id processed", true},
		{"dash", "connection - closed", true},
		{"at sign", "user@host connected", true},
		{"hash", "processing #123", true},
		{"dollar", "price is $100", true},
		{"ellipsis", "something went wrong...", true},
		{"slash", "loading /etc/config", true},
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
			"english-only":     true,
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

func TestLowercaseRule_Fix(t *testing.T) {
	rule := &rules.LowercaseRule{}

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"uppercase", "Starting server", "starting server"},
		{"already lowercase", "starting server", "starting server"},
		{"empty", "", ""},
		{"single letter", "A", "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rule.Fix(rules.MessageInfo{Value: tt.value})
			if got != tt.want {
				t.Errorf("Fix(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestEnglishOnlyRule_Fix(t *testing.T) {
	rule := &rules.EnglishOnlyRule{}

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"mixed removes non-ascii", "server \u0437\u0430\u043f\u0443\u0441\u043a started", "server started"},
		{"trailing space cleaned", "\u0437\u0430\u043f\u0443\u0441\u043a server", "server"},
		{"only non-ascii returns original", "\u0437\u0430\u043f\u0443\u0441\u043a", "\u0437\u0430\u043f\u0443\u0441\u043a"},
		{"pure english unchanged", "hello world", "hello world"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rule.Fix(rules.MessageInfo{Value: tt.value})
			if got != tt.want {
				t.Errorf("Fix(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestNoSpecialCharsRule_Fix(t *testing.T) {
	rule := &rules.NoSpecialCharsRule{}

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"remove exclamation", "server started!", "server started"},
		{"remove emoji", "server started \U0001f680", "server started"},
		{"remove ellipsis", "something went wrong...", "something went wrong"},
		{"remove dot", "config.yaml loaded", "configyaml loaded"},
		{"remove colon spaces", "key: value", "key value"},
		{"remove underscore", "user_id processed", "userid processed"},
		{"clean unchanged", "server started", "server started"},
		{"only special returns original", "...", "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rule.Fix(rules.MessageInfo{Value: tt.value})
			if got != tt.want {
				t.Errorf("Fix(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestSensitiveDataRule_Fix(t *testing.T) {
	rule := &rules.SensitiveDataRule{Keywords: rules.DefaultSensitiveKeywords}

	tests := []struct {
		name     string
		value    string
		inConcat bool
		want     string
	}{
		{"keyword colon", "password: secret123", false, "password: [REDACTED]"},
		{"keyword equals", "token=abc123", false, "token=[REDACTED]"},
		{"concat returns original", "user password: ", true, "user password: "},
		{"no sensitive unchanged", "hello world", false, "hello world"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := rules.MessageInfo{Value: tt.value, InConcat: tt.inConcat}
			got := rule.Fix(info)
			if got != tt.want {
				t.Errorf("Fix(%q, inConcat=%v) = %q, want %q", tt.value, tt.inConcat, got, tt.want)
			}
		})
	}
}

func TestSensitiveDataRule_Fix_CustomPattern(t *testing.T) {
	pat := regexp.MustCompile(`(?i)x-api-token:\s*\S+`)
	rule := &rules.SensitiveDataRule{
		Keywords: nil,
		Patterns: []*regexp.Regexp{pat},
	}

	info := rules.MessageInfo{Value: "header x-api-token: abc123 sent"}
	got := rule.Fix(info)
	want := "header [REDACTED] sent"
	if got != want {
		t.Errorf("Fix = %q, want %q", got, want)
	}
}

func TestComposedFix(t *testing.T) {
	allRules := rules.BuildRules(rules.RulesConfig{})

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"uppercase + exclamation", "Error!", "error"},
		{"uppercase + ellipsis", "Processing...", "processing"},
		{"uppercase only", "Starting server", "starting server"},
		{"uppercase + colon", "Status: ok", "status ok"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := rules.MessageInfo{Value: tt.value}
			current := tt.value
			for _, rule := range allRules {
				diags := rule.Check(info)
				if len(diags) > 0 {
					fixInfo := info
					fixInfo.Value = current
					current = rule.Fix(fixInfo)
				}
			}
			if current != tt.want {
				t.Errorf("composed fix(%q) = %q, want %q", tt.value, current, tt.want)
			}
		})
	}
}
