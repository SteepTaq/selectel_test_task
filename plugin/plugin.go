//go:build plugin

package main

import (
	"golang.org/x/tools/go/analysis"

	"github.com/egefr/loglint/pkg/analyzer"
)

// New is the entry point for the golangci-lint Go plugin system.
// It returns the loglint analyzer(s) for integration into golangci-lint.
func New(conf any) ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{analyzer.Analyzer}, nil
}
