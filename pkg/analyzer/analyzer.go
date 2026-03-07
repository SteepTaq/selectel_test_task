package analyzer

import (
	"flag"
	"fmt"
	"go/ast"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/SteepTaq/selectel_test_task/pkg/analyzer/rules"
	"github.com/SteepTaq/selectel_test_task/pkg/config"
)

var (
	flagConfigPath        string
	flagDisabledRules     string
	flagExtraKeywords     string
	flagSensitivePatterns string
)

var Analyzer = &analysis.Analyzer{
	Name:     "loglint",
	Doc:      "checks log messages for common issues: lowercase start, English-only text, no special characters, no sensitive data",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func init() {
	Analyzer.Flags = initFlags()
}

func initFlags() flag.FlagSet {
	var fs flag.FlagSet
	fs.StringVar(&flagConfigPath, "config", "", "path to loglint JSON config file")
	fs.StringVar(&flagDisabledRules, "disabled-rules", "", "comma-separated list of rules to disable")
	fs.StringVar(&flagExtraKeywords, "extra-keywords", "", "comma-separated list of additional sensitive keywords")
	fs.StringVar(&flagSensitivePatterns, "sensitive-patterns", "", "comma-separated list of regex patterns for sensitive data")
	return fs
}

func run(pass *analysis.Pass) (interface{}, error) {
	cfg, err := buildConfig()
	if err != nil {
		return nil, err
	}

	activeRules := rules.BuildRules(cfg)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		logCall := DetectLogCall(pass, call)
		if logCall == nil {
			return
		}

		for _, msg := range logCall.Messages {
			var allDiags []analysis.Diagnostic
			var firedRules []rules.Rule

			for _, rule := range activeRules {
				diags := rule.Check(msg)
				for i := range diags {
					diags[i].Message = fmt.Sprintf("[%s] %s", rule.Name(), diags[i].Message)
				}
				if len(diags) > 0 {
					allDiags = append(allDiags, diags...)
					firedRules = append(firedRules, rule)
				}
			}

			if len(allDiags) > 0 && msg.Pos.IsValid() && msg.End.IsValid() {
				if fix := composeFix(msg, firedRules); fix != msg.Value {
					allDiags[0].SuggestedFixes = []analysis.SuggestedFix{
						{
							Message: "apply loglint fixes",
							TextEdits: []analysis.TextEdit{
								{
									Pos:     msg.Pos,
									End:     msg.End,
									NewText: []byte(strconv.Quote(fix)),
								},
							},
						},
					}
				}
			}

			for _, d := range allDiags {
				pass.Report(d)
			}
		}
	})

	return nil, nil
}

func composeFix(msg rules.MessageInfo, firedRules []rules.Rule) string {
	current := msg
	for _, rule := range firedRules {
		current.Value = rule.Fix(current)
	}
	return current.Value
}

func buildConfig() (rules.RulesConfig, error) {
	fileCfg, err := config.Load(flagConfigPath)
	if err != nil {
		return rules.RulesConfig{}, err
	}

	flagCfg := parseFlagOverrides()
	fileCfg.Merge(flagCfg)

	disabled := make(map[string]bool, len(fileCfg.DisabledRules))
	for _, name := range fileCfg.DisabledRules {
		disabled[name] = true
	}

	var patterns []*regexp.Regexp
	for _, pat := range fileCfg.SensitivePatterns {
		re, err := regexp.Compile(pat)
		if err != nil {
			return rules.RulesConfig{}, fmt.Errorf("invalid sensitive pattern %q: %w", pat, err)
		}
		patterns = append(patterns, re)
	}

	return rules.RulesConfig{
		DisabledRules:     disabled,
		ExtraKeywords:     fileCfg.ExtraKeywords,
		SensitivePatterns: patterns,
	}, nil
}

func parseFlagOverrides() *config.Config {
	cfg := &config.Config{}
	if flagDisabledRules != "" {
		cfg.DisabledRules = splitCSV(flagDisabledRules)
	}
	if flagExtraKeywords != "" {
		cfg.ExtraKeywords = splitCSV(flagExtraKeywords)
	}
	if flagSensitivePatterns != "" {
		cfg.SensitivePatterns = splitCSV(flagSensitivePatterns)
	}
	return cfg
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			result = append(result, v)
		}
	}
	return result
}
