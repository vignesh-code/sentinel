package config

import "log/slog"

// redacted is what a Secret shows instead of its value.
const redacted = "***"

// Secret holds a sensitive value such as an API key and never prints it.
//
// Why a type and not a plain string: secrets leak through logging by
// accident. Someone writes logger.Info("starting", "config", cfg) to debug a
// problem, and the API key inside cfg ends up in the log system, readable by
// everyone with log access. A Secret prints as "***" everywhere: fmt verbs
// (%v, %+v, %#v, %s, %q), JSON and slog. The only way to get the value is to
// call Reveal, which is easy to spot in code review.
//
//	key := config.NewSecret("sk-live-123")
//	fmt.Println(key)          // ***
//	client.SetKey(key.Reveal()) // the one place the real value is used
//
// The value lives in an unexported field, so it can't be read by converting
// the Secret to a string.
type Secret struct {
	value string
}

// NewSecret wraps value in a Secret.
func NewSecret(value string) Secret {
	return Secret{value: value}
}

// Reveal returns the real value. Use it only where the value is sent to the
// system that needs it, never for logging.
func (s Secret) Reveal() string {
	return s.value
}

// IsSet reports whether the secret has a non-empty value.
func (s Secret) IsSet() bool {
	return s.value != ""
}

// String implements fmt.Stringer (used by %v, %s, %q and Println).
func (s Secret) String() string {
	return redacted
}

// GoString implements fmt.GoStringer (used by %#v).
func (s Secret) GoString() string {
	return `config.Secret("` + redacted + `")`
}

// MarshalJSON implements json.Marshaler, so a Secret inside a struct that is
// encoded as JSON (including slog's JSON handler) shows as "***".
func (s Secret) MarshalJSON() ([]byte, error) {
	return []byte(`"` + redacted + `"`), nil
}

// LogValue implements slog.LogValuer, used when a Secret is logged directly.
func (s Secret) LogValue() slog.Value {
	return slog.StringValue(redacted)
}
