package logger

import (
	"log/slog"
	"os"
)

func NewLogger(level string) *slog.Logger {

	lvl := slog.LevelDebug
	switch level {
	case "error":
		lvl = slog.LevelError
	case "info":
		lvl = slog.LevelInfo
	case "warn":
		lvl = slog.LevelWarn
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     lvl,
	}))
}
