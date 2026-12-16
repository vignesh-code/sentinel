package logging_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/vignesh-code/sentinel/libs/go/logging"
)

func TestJSONLineHasStandardFields(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	logger := logging.New(&buf, logging.Options{Service: "router"})
	logger.Info("request done", "status", 200, "path", "/healthz")

	// Each line must be valid JSON that a log system can parse.
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, buf.String())
	}

	want := map[string]any{
		"level":   "INFO",
		"msg":     "request done",
		"service": "router",
		"status":  float64(200), // JSON numbers decode as float64
		"path":    "/healthz",
	}
	for key, v := range want {
		if line[key] != v {
			t.Errorf("%s = %v, want %v", key, line[key], v)
		}
	}
	if _, ok := line["time"]; !ok {
		t.Error("missing time field")
	}
}

func TestLevelFiltering(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		level     slog.Leveler
		wantDebug bool
		wantInfo  bool
	}{
		{name: "nil defaults to info", level: nil, wantDebug: false, wantInfo: true},
		{name: "debug shows everything", level: slog.LevelDebug, wantDebug: true, wantInfo: true},
		{name: "warn hides info", level: slog.LevelWarn, wantDebug: false, wantInfo: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			logger := logging.New(&buf, logging.Options{Service: "s", Level: tt.level})
			logger.Debug("debug-line")
			logger.Info("info-line")

			out := buf.String()
			if got := strings.Contains(out, "debug-line"); got != tt.wantDebug {
				t.Errorf("debug written = %v, want %v", got, tt.wantDebug)
			}
			if got := strings.Contains(out, "info-line"); got != tt.wantInfo {
				t.Errorf("info written = %v, want %v", got, tt.wantInfo)
			}
		})
	}
}

// A LevelVar lets a running service change its level (e.g. to debug while
// investigating) without a restart.
func TestLevelVarChangesAtRuntime(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	var level slog.LevelVar // starts at info
	logger := logging.New(&buf, logging.Options{Service: "s", Level: &level})

	logger.Debug("hidden")
	level.Set(slog.LevelDebug)
	logger.Debug("shown")

	out := buf.String()
	if strings.Contains(out, "hidden") || !strings.Contains(out, "shown") {
		t.Errorf("unexpected output:\n%s", out)
	}
}

func TestFormats(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format   string
		wantJSON bool
	}{
		{format: logging.FormatJSON, wantJSON: true},
		{format: "", wantJSON: true},
		{format: "jsn", wantJSON: true}, // typo still gives structured JSON
		{format: logging.FormatText, wantJSON: false},
	}
	for _, tt := range tests {
		t.Run("format="+tt.format, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			logging.New(&buf, logging.Options{Service: "router", Format: tt.format}).Info("hello")

			isJSON := json.Valid(bytes.TrimSpace(buf.Bytes()))
			if isJSON != tt.wantJSON {
				t.Errorf("JSON = %v, want %v: %s", isJSON, tt.wantJSON, buf.String())
			}
			if !strings.Contains(buf.String(), "router") {
				t.Errorf("service missing: %s", buf.String())
			}
		})
	}
}
