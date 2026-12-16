package config_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/vignesh-code/sentinel/libs/go/config"
)

const fakeKey = "sk-test-do-not-print-me"

// A config struct the way a service would write one.
type serviceConfig struct {
	config.Base
	APIKey config.Secret
}

// The secret must not appear in any way a person might print or log config.
func TestSecretNeverPrinted(t *testing.T) {
	t.Parallel()

	cfg := serviceConfig{APIKey: config.NewSecret(fakeKey)}

	jsonBytes, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	logger.Info("config loaded", "config", cfg, "key", cfg.APIKey)

	outputs := map[string]string{
		"%v":           fmt.Sprintf("%v", cfg),
		"%+v":          fmt.Sprintf("%+v", cfg),
		"%#v":          fmt.Sprintf("%#v", cfg),
		"%s on secret": fmt.Sprintf("%s", cfg.APIKey), //nolint:staticcheck // the %s verb is exactly what is being tested
		"%q on secret": fmt.Sprintf("%q", cfg.APIKey),
		"%x on secret": fmt.Sprintf("%x", cfg.APIKey),
		"json.Marshal": string(jsonBytes),
		"slog JSON":    logBuf.String(),
		"Println":      fmt.Sprintln(cfg.APIKey),
	}
	for how, out := range outputs {
		if strings.Contains(out, fakeKey) {
			t.Errorf("%s leaked the secret: %s", how, out)
		}
		if !strings.Contains(out, "***") && how != "%x on secret" {
			t.Errorf("%s does not show the redacted marker: %s", how, out)
		}
	}
}

func TestSecretReveal(t *testing.T) {
	t.Parallel()

	s := config.NewSecret(fakeKey)
	if s.Reveal() != fakeKey {
		t.Errorf("Reveal() = %q", s.Reveal())
	}
	if !s.IsSet() {
		t.Error("IsSet() = false for a non-empty secret")
	}
	if (config.Secret{}).IsSet() {
		t.Error("IsSet() = true for an empty secret")
	}

	l := config.NewLoader(env(map[string]string{"SENTINEL_API_KEY": fakeKey}))
	if got := l.Secret("API_KEY").Reveal(); got != fakeKey {
		t.Errorf("Loader.Secret: got %q", got)
	}
	if l.Secret("MISSING").IsSet() {
		t.Error("an unset secret should not be set")
	}
	if err := l.Err(); err != nil {
		t.Errorf("optional Secret must not record an error: %v", err)
	}
}
