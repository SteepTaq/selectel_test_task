package main

import "log/slog"

func main() {
	slog.Info("Starting server on port 8080")
	slog.Warn("ошибка подключения")
	slog.Error("connection failed!!!")
	slog.Info("retrying...")
	password := "secret"
	slog.Info("user password " + password)
	slog.Info("server started successfully")
}
