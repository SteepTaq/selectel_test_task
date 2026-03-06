package analyzer

import (
	"flag"
	"fmt"
	"go/ast"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/egefr/loglint/pkg/analyzer/rules"
	"github.com/egefr/loglint/pkg/config"
)

var (
	flagConfigPath        string
	flagDisabledRules     string
	flagExtraKeywords     string
	flagSensitivePatterns string
)

// Analyzer is the main analysis.Analyzer for log message linting.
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

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		logCall := DetectLogCall(pass, call)
		if logCall == nil {
			return
		}

		for _, msg := range logCall.Messages {
			for _, rule := range activeRules {
				for _, d := range rule.Check(msg) {
					d.Message = fmt.Sprintf("[%s] %s", rule.Name(), d.Message)
					pass.Report(d)
				}
			}
		}
	})

	return nil, nil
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
