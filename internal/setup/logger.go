package setup

import (
	"log/slog"
	"os"
	"strings"
)

// NewLogger builds the service's slog JSON logger and installs it as the
// process default, so backbone modules that fall back to slog.Default()
// share the same output.
func NewLogger(cfg *Settings) *slog.Logger {
	var level slog.Level
	switch strings.ToLower(cfg.LogLevel) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})).
		With("app", cfg.AppName, "env", cfg.AppEnv)
	slog.SetDefault(log)
	return log
}
