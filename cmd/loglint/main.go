package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/SteepTaq/selectel_test_task/pkg/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
