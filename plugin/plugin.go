//go:build plugin

package main

import (
	"golang.org/x/tools/go/analysis"

	"github.com/SteepTaq/loglint/pkg/analyzer"
)

func New(conf any) ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{analyzer.Analyzer}, nil
}
