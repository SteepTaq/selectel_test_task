package slogtest

import "log/slog"

func exampleSlog() {
	// Rule 1: lowercase start
	slog.Info("Starting server on port 8080") // want `log message should start with a lowercase letter`
	slog.Info("starting server on port 8080") // OK

	// Rule 2: English only
	slog.Warn("\u0437\u0430\u043f\u0443\u0441\u043a \u0441\u0435\u0440\u0432\u0435\u0440\u0430")           // want `log message must contain only English characters`
	slog.Error("\u043e\u0448\u0438\u0431\u043a\u0430 \u043f\u043e\u0434\u043a\u043b\u044e\u0447\u0435\u043d\u0438\u044f \u043a \u0431\u0430\u0437\u0435 \u0434\u0430\u043d\u043d\u044b\u0445") // want `log message must contain only English characters`
	slog.Info("starting server")              // OK

	// Rule 3: special characters and emoji
	slog.Info("server started!\U0001f680")    // want `log message must not contain special characters or emoji`
	slog.Error("connection failed!!!")    // want `log message must not contain special characters or emoji`
	slog.Info("server started")           // OK

	// Rule 4: sensitive data
	password := "secret123"
	slog.Info("user password: " + password) // want `log message may contain sensitive data`
	slog.Info("user authenticated")         // OK
	slog.Info("token validated")            // OK

	// Rule 1 + Rule 2 combined
	slog.Info("\u0417\u0430\u043f\u0443\u0441\u043a") // want `log message should start with a lowercase letter` `log message must contain only English characters`

	// Multiple rules: uppercase + special chars
	slog.Info("Error!") // want `log message should start with a lowercase letter` `log message must not contain special characters or emoji`
}

func exampleSlogLogger() {
	logger := slog.Default()

	logger.Info("Starting server") // want `log message should start with a lowercase letter`
	logger.Info("starting server") // OK
	logger.Warn("\u043f\u0440\u0435\u0434\u0443\u043f\u0440\u0435\u0436\u0434\u0435\u043d\u0438\u0435")    // want `log message must contain only English characters`
	logger.Error("failed!")        // want `log message must not contain special characters or emoji`
}
