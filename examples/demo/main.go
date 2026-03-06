// Package main is a demo for loglint: run from repo root:
//
//	./bin/loglint ./examples/...
//
// to see linter output. Use -fix to auto-fix rule 1 and 3.
package main

import "log/slog"

func main() {
	slog.Info("Starting server on port 8080")
	slog.Info("starting server")
	slog.Warn("ошибка подключения")
	slog.Info("server started!")
	password := "secret"
	slog.Info("password: " + password)
	slog.Info("request completed")
}
