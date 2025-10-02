package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger wraps zap.Logger to provide application-wide logging
type Logger struct {
	*zap.Logger
}

// Config holds logger configuration
type Config struct {
	Level       string // debug, info, warn, error
	Environment string // development, production
	OutputPaths []string
}

// New creates a new logger with the given configuration
func New(cfg Config) (*Logger, error) {
	var zapConfig zap.Config

	if cfg.Environment == "production" {
		zapConfig = zap.NewProductionConfig()
	} else {
		zapConfig = zap.NewDevelopmentConfig()
	}

	// Set log level
	level, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		level = zapcore.InfoLevel
	}
	zapConfig.Level = zap.NewAtomicLevelAt(level)

	// Set output paths
	if len(cfg.OutputPaths) > 0 {
		zapConfig.OutputPaths = cfg.OutputPaths
	}

	// Build logger
	zapLogger, err := zapConfig.Build(
		zap.AddCallerSkip(1), // Skip one level to show correct caller
	)
	if err != nil {
		return nil, err
	}

	return &Logger{Logger: zapLogger}, nil
}

// NewDevelopment creates a development logger with debug level
func NewDevelopment() (*Logger, error) {
	return New(Config{
		Level:       "debug",
		Environment: "development",
		OutputPaths: []string{"stdout"},
	})
}

// NewProduction creates a production logger with info level
func NewProduction() (*Logger, error) {
	return New(Config{
		Level:       "info",
		Environment: "production",
		OutputPaths: []string{"stdout"},
	})
}

// Default returns a default development logger
// Panics if logger creation fails (only for convenience in initialization)
func Default() *Logger {
	logger, err := NewDevelopment()
	if err != nil {
		panic("failed to create default logger: " + err.Error())
	}
	return logger
}

// With creates a child logger with additional fields
func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{Logger: l.Logger.With(fields...)}
}

// Named creates a named logger
func (l *Logger) Named(name string) *Logger {
	return &Logger{Logger: l.Logger.Named(name)}
}

// Sync flushes any buffered log entries
func (l *Logger) Sync() error {
	return l.Logger.Sync()
}
