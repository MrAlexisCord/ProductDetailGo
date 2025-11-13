package logger

import (
	"log/slog"
	"os"

	"project/internal/application/contracts"
)

// Logger implementa la interfaz contracts.Logger usando slog
type Logger struct {
	logger *slog.Logger
}

// New crea una nueva instancia del logger
func New() contracts.Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	
	handler := slog.NewTextHandler(os.Stdout, opts)
	logger := slog.New(handler)
	
	return &Logger{
		logger: logger,
	}
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, args ...any) {
	l.logger.Debug(msg, args...)
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...any) {
	l.logger.Info(msg, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, args ...any) {
	l.logger.Warn(msg, args...)
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...any) {
	l.logger.Error(msg, args...)
}