package config_test

import (
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/vignesh-code/sentinel/libs/go/config"
)

// env returns a LookupFunc backed by a map, so tests never read or change the
// real process environment (and can run in parallel).
func env(vars map[string]string) config.LookupFunc {
	return func(key string) (string, bool) {
		v, ok := vars[key]
		return v, ok
	}
}

// Table-driven test: each row is one scenario. Adding a case is one line, and
// a failure names the row that broke.
func TestLoadBase(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		vars    map[string]string
		want    config.Base
		wantErr []string // substrings that must appear in the error; nil = no error
	}{
		{
			name: "defaults when nothing is set",
			vars: map[string]string{},
			want: config.Base{HTTPPort: 8080, LogLevel: slog.LevelInfo, LogFormat: "json", ShutdownTimeout: 10 * time.Second},
		},
		{
			name: "empty values count as not set",
			vars: map[string]string{"SENTINEL_HTTP_PORT": "", "SENTINEL_LOG_LEVEL": "  "},
			want: config.Base{HTTPPort: 8080, LogLevel: slog.LevelInfo, LogFormat: "json", ShutdownTimeout: 10 * time.Second},
		},
		{
			name: "all values set",
			vars: map[string]string{
				"SENTINEL_HTTP_PORT":        "9000",
				"SENTINEL_LOG_LEVEL":        "debug",
				"SENTINEL_LOG_FORMAT":       "TEXT",
				"SENTINEL_SHUTDOWN_TIMEOUT": "30s",
			},
			want: config.Base{HTTPPort: 9000, LogLevel: slog.LevelDebug, LogFormat: "text", ShutdownTimeout: 30 * time.Second},
		},
		{
			name:    "port out of range",
			vars:    map[string]string{"SENTINEL_HTTP_PORT": "80800"},
			wantErr: []string{`SENTINEL_HTTP_PORT="80800": must be between 1 and 65535`},
		},
		{
			name:    "port not a number",
			vars:    map[string]string{"SENTINEL_HTTP_PORT": "http"},
			wantErr: []string{`SENTINEL_HTTP_PORT="http": must be a whole number`},
		},
		{
			name:    "bad log level",
			vars:    map[string]string{"SENTINEL_LOG_LEVEL": "verbose"},
			wantErr: []string{"SENTINEL_LOG_LEVEL", "debug, info, warn, error"},
		},
		{
			name:    "bad log format",
			vars:    map[string]string{"SENTINEL_LOG_FORMAT": "xml"},
			wantErr: []string{`SENTINEL_LOG_FORMAT="xml": must be one of: json, text`},
		},
		{
			name:    "duration without unit",
			vars:    map[string]string{"SENTINEL_SHUTDOWN_TIMEOUT": "10"},
			wantErr: []string{"SENTINEL_SHUTDOWN_TIMEOUT", "must be a duration"},
		},
		{
			name:    "negative duration",
			vars:    map[string]string{"SENTINEL_SHUTDOWN_TIMEOUT": "-5s"},
			wantErr: []string{"must not be negative"},
		},
		{
			name: "every error is reported, not just the first",
			vars: map[string]string{
				"SENTINEL_HTTP_PORT":  "0",
				"SENTINEL_LOG_FORMAT": "xml",
			},
			wantErr: []string{"SENTINEL_HTTP_PORT", "SENTINEL_LOG_FORMAT"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			l := config.NewLoader(env(tt.vars))
			got := config.LoadBase(l)
			err := l.Err()

			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got != tt.want {
					t.Errorf("got %+v, want %+v", got, tt.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected an error containing %q, got none", tt.wantErr)
			}
			for _, sub := range tt.wantErr {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q does not contain %q", err, sub)
				}
			}
		})
	}
}

func TestLoaderRequired(t *testing.T) {
	t.Parallel()

	l := config.NewLoader(env(map[string]string{"SENTINEL_NAME": "router"}))
	if got := l.RequiredString("NAME"); got != "router" {
		t.Errorf("RequiredString(NAME) = %q, want %q", got, "router")
	}
	_ = l.RequiredString("UPSTREAM_URL")
	_ = l.RequiredSecret("API_KEY")

	err := l.Err()
	if err == nil {
		t.Fatal("expected errors for the two missing settings")
	}
	for _, want := range []string{
		"SENTINEL_UPSTREAM_URL: required but not set",
		"SENTINEL_API_KEY: required but not set",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

// Errors can be inspected as values, not only as text.
func TestFieldErrorAs(t *testing.T) {
	t.Parallel()

	l := config.NewLoader(env(map[string]string{"SENTINEL_RETRIES": "many"}))
	_ = l.Int("RETRIES", 3, 0, 10)

	var fe *config.FieldError
	if !errors.As(l.Err(), &fe) {
		t.Fatalf("expected a *config.FieldError, got %T", l.Err())
	}
	if fe.Key != "SENTINEL_RETRIES" || fe.Value != "many" {
		t.Errorf("got Key=%q Value=%q", fe.Key, fe.Value)
	}
}

func TestLoaderBoolAndString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		value   string
		want    bool
		wantErr bool
	}{
		{name: "unset uses default", value: "", want: true},
		{name: "true", value: "true", want: true},
		{name: "zero", value: "0", want: false},
		{name: "garbage", value: "yes please", want: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l := config.NewLoader(env(map[string]string{"SENTINEL_FLAG": tt.value}))
			if got := l.Bool("FLAG", true); got != tt.want {
				t.Errorf("Bool = %v, want %v", got, tt.want)
			}
			if gotErr := l.Err() != nil; gotErr != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", l.Err(), tt.wantErr)
			}
		})
	}

	l := config.NewLoader(env(map[string]string{"SENTINEL_REGION": " eu-west "}))
	if got := l.String("REGION", "us"); got != "eu-west" {
		t.Errorf("String trims spaces: got %q", got)
	}
	if got := l.String("ZONE", "a"); got != "a" {
		t.Errorf("String default: got %q", got)
	}
}
