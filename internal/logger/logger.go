package logger

import (
	"io"
	"log/slog"
	"os"
)

type Logger struct {
	sl *slog.Logger
}

func New(serviceName string) *Logger {
	return NewWithWriter(serviceName, os.Stdout)
}

func NewWithWriter(serviceName string, w io.Writer) *Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	handler := slog.NewJSONHandler(w, opts)

	return &Logger{
		sl: slog.New(handler).With("service", serviceName),
	}
}

func NewDiscard() *Logger {
	return &Logger{
		sl: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

func (l *Logger) Info(msg string, args ...any) {
	l.sl.Info(msg, args...)
}

func (l *Logger) Debug(msg string, args ...any) {
	l.sl.Debug(msg, args...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.sl.Warn(msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.sl.Error(msg, args...)
}
