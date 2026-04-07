package logger

import (
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

// New creates a zerolog.Logger configured for the given level and environment.
func New(level, env string) zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339

	var l zerolog.Level
	switch strings.ToLower(level) {
	case "trace":
		l = zerolog.TraceLevel
	case "debug":
		l = zerolog.DebugLevel
	case "warn", "warning":
		l = zerolog.WarnLevel
	case "error":
		l = zerolog.ErrorLevel
	default:
		l = zerolog.InfoLevel
	}

	// Pretty-print in development; structured JSON in production
	if env == "development" || env == "dev" {
		return zerolog.New(
			zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339},
		).Level(l).With().Timestamp().Caller().Logger()
	}

	return zerolog.New(os.Stdout).Level(l).With().Timestamp().Logger()
}
