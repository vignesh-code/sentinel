// Package config loads a service's settings from environment variables
// (ADR-0008).
//
// # Why
//
// The same container image runs on a laptop, in CI and in Kubernetes. What
// changes between them is configuration, so it comes from the environment,
// not from files baked into the image. Environment variables are plain
// strings, though: "8080", "10s", "debug". This package turns them into
// typed values (int, time.Duration, slog.Level) once, at startup, and checks
// them. If anything is wrong the service exits immediately with every
// problem listed, instead of failing later in a confusing way.
//
// # Example
//
//	l := config.NewLoader(os.LookupEnv)
//	cfg := RouterConfig{
//		Base:   config.LoadBase(l),
//		APIKey: l.RequiredSecret("ANTHROPIC_API_KEY"),
//	}
//	if err := l.Err(); err != nil {
//		fmt.Fprintln(os.Stderr, "config error:\n"+err.Error())
//		os.Exit(1)
//	}
//
// With SENTINEL_HTTP_PORT=80800 and no API key set, that prints:
//
//	config error:
//	SENTINEL_HTTP_PORT="80800": must be between 1 and 65535
//	SENTINEL_ANTHROPIC_API_KEY: required but not set
//
// # Naming
//
// Every key is read with the SENTINEL_ prefix: l.Int("HTTP_PORT", ...) reads
// SENTINEL_HTTP_PORT. An empty value counts as "not set", so a blank line in
// .env behaves the same as a missing one.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

// Prefix is put in front of every key the Loader reads.
const Prefix = "SENTINEL_"

// Log formats accepted for SENTINEL_LOG_FORMAT.
const (
	LogFormatJSON = "json"
	LogFormatText = "text"
)

// LookupFunc finds an environment variable. os.LookupEnv has this signature;
// tests pass a function backed by a map, so they never touch the real
// environment.
type LookupFunc func(key string) (value string, ok bool)

// FieldError describes one setting that could not be used.
type FieldError struct {
	// Key is the full variable name, including the prefix.
	Key string
	// Value is the raw value, or "" when the variable is not set or is secret.
	Value string
	// Reason says what is wrong, e.g. "must be between 1 and 65535".
	Reason string
	// secret hides Value in Error().
	secret bool
}

// Error implements the error interface.
func (e *FieldError) Error() string {
	if e.Value == "" || e.secret {
		return e.Key + ": " + e.Reason
	}
	return fmt.Sprintf("%s=%q: %s", e.Key, e.Value, e.Reason)
}

// Loader reads typed values and collects every error, so a service can report
// all configuration problems at once. Each method returns a usable value even
// on error (the default or zero value); always call Err before using them.
type Loader struct {
	lookup LookupFunc
	errs   []error
}

// NewLoader returns a Loader that reads variables with lookup, usually
// os.LookupEnv.
func NewLoader(lookup LookupFunc) *Loader {
	return &Loader{lookup: lookup}
}

// Err returns every error recorded so far, joined into one (one per line),
// or nil if all settings were valid.
func (l *Loader) Err() error {
	return errors.Join(l.errs...)
}

// get returns the full variable name, the trimmed value and whether it is set.
// An empty or all-whitespace value counts as not set.
func (l *Loader) get(key string) (name, value string, ok bool) {
	name = Prefix + key
	v, found := l.lookup(name)
	v = strings.TrimSpace(v)
	if !found || v == "" {
		return name, "", false
	}
	return name, v, true
}

func (l *Loader) fail(name, value, reason string) {
	l.errs = append(l.errs, &FieldError{Key: name, Value: value, Reason: reason})
}

// String returns the value of key, or def if it is not set.
func (l *Loader) String(key, def string) string {
	if _, v, ok := l.get(key); ok {
		return v
	}
	return def
}

// RequiredString returns the value of key and records an error if it is not
// set.
func (l *Loader) RequiredString(key string) string {
	name, v, ok := l.get(key)
	if !ok {
		l.fail(name, "", "required but not set")
	}
	return v
}

// Int returns key as an integer between minV and maxV (inclusive), or def if
// it is not set.
func (l *Loader) Int(key string, def, minV, maxV int) int {
	name, v, ok := l.get(key)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		l.fail(name, v, "must be a whole number")
		return def
	}
	if n < minV || n > maxV {
		l.fail(name, v, fmt.Sprintf("must be between %d and %d", minV, maxV))
		return def
	}
	return n
}

// Bool returns key as a boolean (true/false, 1/0, t/f), or def if it is not
// set.
func (l *Loader) Bool(key string, def bool) bool {
	name, v, ok := l.get(key)
	if !ok {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		l.fail(name, v, "must be true or false")
		return def
	}
	return b
}

// Duration returns key as a time.Duration written like "500ms", "10s" or
// "1m30s", or def if it is not set. Negative durations are rejected.
func (l *Loader) Duration(key string, def time.Duration) time.Duration {
	name, v, ok := l.get(key)
	if !ok {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		l.fail(name, v, `must be a duration such as "500ms", "10s" or "1m"`)
		return def
	}
	if d < 0 {
		l.fail(name, v, "must not be negative")
		return def
	}
	return d
}

// OneOf returns key if it matches one of allowed (ignoring case), or def if
// it is not set. The returned value is spelled as in allowed.
func (l *Loader) OneOf(key, def string, allowed ...string) string {
	name, v, ok := l.get(key)
	if !ok {
		return def
	}
	for _, a := range allowed {
		if strings.EqualFold(v, a) {
			return a
		}
	}
	l.fail(name, v, "must be one of: "+strings.Join(allowed, ", "))
	return def
}

// LogLevel returns key as a slog.Level (debug, info, warn or error, any
// case), or def if it is not set.
func (l *Loader) LogLevel(key string, def slog.Level) slog.Level {
	name, v, ok := l.get(key)
	if !ok {
		return def
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(v)); err != nil {
		l.fail(name, v, "must be one of: debug, info, warn, error")
		return def
	}
	return level
}

// Secret returns key as a Secret, which never prints its value. An unset key
// gives an empty Secret; check it with IsSet.
func (l *Loader) Secret(key string) Secret {
	_, v, _ := l.get(key)
	return NewSecret(v)
}

// RequiredSecret is like Secret but records an error if key is not set.
func (l *Loader) RequiredSecret(key string) Secret {
	name, v, ok := l.get(key)
	if !ok {
		l.errs = append(l.errs, &FieldError{Key: name, Reason: "required but not set", secret: true})
	}
	return NewSecret(v)
}

// Base holds the settings every Sentinel service has. Services embed it in
// their own config struct and add their own fields.
type Base struct {
	// HTTPPort is the port the HTTP server listens on (SENTINEL_HTTP_PORT).
	HTTPPort int
	// LogLevel is the lowest level that is logged (SENTINEL_LOG_LEVEL).
	LogLevel slog.Level
	// LogFormat is LogFormatJSON or LogFormatText (SENTINEL_LOG_FORMAT).
	LogFormat string
	// ShutdownTimeout is how long in-flight requests get to finish after
	// SIGTERM before the server stops anyway (SENTINEL_SHUTDOWN_TIMEOUT).
	ShutdownTimeout time.Duration
}

// Defaults for Base.
const (
	DefaultHTTPPort        = 8080
	DefaultShutdownTimeout = 10 * time.Second
)

// LoadBase reads the shared settings. Errors are recorded in l.
func LoadBase(l *Loader) Base {
	return Base{
		HTTPPort:        l.Int("HTTP_PORT", DefaultHTTPPort, 1, 65535),
		LogLevel:        l.LogLevel("LOG_LEVEL", slog.LevelInfo),
		LogFormat:       l.OneOf("LOG_FORMAT", LogFormatJSON, LogFormatJSON, LogFormatText),
		ShutdownTimeout: l.Duration("SHUTDOWN_TIMEOUT", DefaultShutdownTimeout),
	}
}
