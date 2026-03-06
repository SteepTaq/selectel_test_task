package zap

// Field is a stub for zap.Field used in testdata.
type Field struct{}

// Logger is a stub for *zap.Logger.
type Logger struct{}

func (l *Logger) Debug(msg string, fields ...Field) {}
func (l *Logger) Info(msg string, fields ...Field)  {}
func (l *Logger) Warn(msg string, fields ...Field)  {}
func (l *Logger) Error(msg string, fields ...Field) {}
func (l *Logger) DPanic(msg string, fields ...Field) {}
func (l *Logger) Fatal(msg string, fields ...Field) {}
func (l *Logger) Panic(msg string, fields ...Field) {}

func (l *Logger) Sugar() *SugaredLogger { return nil }

// SugaredLogger is a stub for *zap.SugaredLogger.
type SugaredLogger struct{}

func (s *SugaredLogger) Debugf(template string, args ...interface{}) {}
func (s *SugaredLogger) Infof(template string, args ...interface{})  {}
func (s *SugaredLogger) Warnf(template string, args ...interface{})  {}
func (s *SugaredLogger) Errorf(template string, args ...interface{}) {}

func (s *SugaredLogger) Debugw(msg string, keysAndValues ...interface{}) {}
func (s *SugaredLogger) Infow(msg string, keysAndValues ...interface{})  {}
func (s *SugaredLogger) Warnw(msg string, keysAndValues ...interface{})  {}
func (s *SugaredLogger) Errorw(msg string, keysAndValues ...interface{}) {}
