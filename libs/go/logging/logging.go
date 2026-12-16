// Package logging builds the structured logger every Sentinel Go service uses.
//
// # Why
//
// A log line is data, not a sentence. Compare:
//
//	log.Printf("user %s failed login, attempt %d", id, n)
//	// 2026/12/16 10:00:00 user u42 failed login, attempt 3
//
//	logger.Info("login failed", "user_id", id, "attempt", n)
//	// {"time":"2026-12-16T10:00:00Z","level":"INFO","msg":"login failed",
//	//  "service":"router","user_id":"u42","attempt":3}
//
// The first can only be searched with text matching. The second can be
// filtered by field ("attempt > 2 and service = router") once logs are
// collected in M1. Every service uses this package, so every line has the
// same keys (time, level, msg, service) and one query works across all of
// them.
//
// # Usage
//
//	logger := logging.New(os.Stdout, logging.Options{
//		Service: "router",
//		Level:   cfg.LogLevel,
//		Format:  cfg.LogFormat,
//	})
//	slog.SetDefault(logger) // so slog.Info(...) anywhere uses it too
//
// Always log key-value pairs ("status", 200), never a formatted message
// (fmt.Sprintf("status %d", 200)). The linter (sloglint) enforces this.
package logging

import (
	"io"
	"log/slog"
)

// Output formats. JSON is for machines (containers, log collection); text is
// easier to read in a local terminal.
const (
	FormatJSON = "json"
	FormatText = "text"
)

// Options configures New.
type Options struct {
	// Service is added to every line as "service". Required in practice: it is
	// how logs from different services are told apart.
	Service string
	// Level is the lowest level written. Nil means slog.LevelInfo. Pass a
	// *slog.LevelVar to change the level while the service runs.
	Level slog.Leveler
	// Format is FormatJSON (the default) or FormatText.
	Format string
}

// New returns a logger that writes to w. Any Format other than FormatText
// gives JSON, so a typo can never silently turn off structured logs.
func New(w io.Writer, opts Options) *slog.Logger {
	level := opts.Level
	if level == nil {
		level = slog.LevelInfo
	}
	handlerOpts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	if opts.Format == FormatText {
		handler = slog.NewTextHandler(w, handlerOpts)
	} else {
		handler = slog.NewJSONHandler(w, handlerOpts)
	}

	return slog.New(handler).With("service", opts.Service)
}
