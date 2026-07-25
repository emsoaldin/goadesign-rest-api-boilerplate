package logging

import (
	"log/slog"
	"os"
	"strings"
)

// Options configures the application logger.
type Options struct {
	// Level is debug, info, warn, or error. Defaults to info.
	Level string
	// Format is "text" (human-readable) or "json". Defaults to text.
	Format string
}

// New builds a structured slog.Logger.
// Use text for local development and json for production aggregators.
func New(opts Options) *slog.Logger {
	level := parseLevel(opts.Level)
	handlerOpts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	switch strings.ToLower(opts.Format) {
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, handlerOpts)
	default:
		handler = slog.NewTextHandler(os.Stdout, handlerOpts)
	}

	return slog.New(handler)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
