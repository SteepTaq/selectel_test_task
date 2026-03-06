package analyzer

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/egefr/loglint/pkg/analyzer/rules"
)

// Analyzer is the main analysis.Analyzer for log message linting.
var Analyzer = &analysis.Analyzer{
	Name:     "loglint",
	Doc:      "checks log messages for common issues: lowercase start, English-only text, no special characters, no sensitive data",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	activeRules := rules.DefaultRules()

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
