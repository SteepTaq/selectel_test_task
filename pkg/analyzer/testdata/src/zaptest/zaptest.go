package zaptest

import "go.uber.org/zap"

func exampleZapLogger() {
	var logger *zap.Logger

	logger.Info("Starting server") // want `log message should start with a lowercase letter`
	logger.Info("starting server") // OK

	logger.Warn("\u0437\u0430\u043f\u0443\u0441\u043a \u0441\u0435\u0440\u0432\u0435\u0440\u0430") // want `log message must contain only English characters`

	logger.Error("connection failed!") // want `log message must not contain special characters or emoji`
	logger.Info("server started")      // OK

	logger.Info("password: secret123") // want `log message must not contain special characters or emoji` `log message may contain sensitive data`
	logger.Info("user authenticated")  // OK
}

func exampleZapSugar() {
	var sugar *zap.SugaredLogger

	sugar.Infow("Starting request", "method", "GET") // want `log message should start with a lowercase letter`
	sugar.Infow("starting request", "method", "GET") // OK

	sugar.Errorf("Failed to connect")            // want `log message should start with a lowercase letter`
	sugar.Warnw("\u043e\u0448\u0438\u0431\u043a\u0430") // want `log message must contain only English characters`
	sugar.Debugw("connected!")                   // want `log message must not contain special characters or emoji`

	sugar.Infow("api_key: abc123") // want `log message must not contain special characters or emoji` `log message may contain sensitive data`
	sugar.Infow("request completed") // OK
}
