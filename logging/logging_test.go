package logging

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInitWritesLogsToFileAndOTLP(t *testing.T) {
	exported := make(chan struct{}, 1)
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/logs" {
			t.Errorf("unexpected OTLP request: %s %s", r.Method, r.URL.Path)
		}
		exported <- struct{}{}
		w.WriteHeader(http.StatusOK)
	}))
	defer collector.Close()

	logFile := filepath.Join(t.TempDir(), "logs", "app.log")
	t.Setenv("LOG_FILE", logFile)
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", collector.URL+"/v1/logs")

	previousLogger := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(previousLogger)
	})

	shutdown, err := Init(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	slog.Info("test request", "method", "GET", "status", http.StatusOK)
	if err := shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), `"msg":"test request"`) {
		t.Fatalf("log file does not contain emitted record: %s", content)
	}

	select {
	case <-exported:
	default:
		t.Fatal("no log record was exported to OTLP")
	}
}

func TestRateLimitedErrorHandlerSuppressesRepeatedErrors(t *testing.T) {
	var output strings.Builder
	handler := &rateLimitedErrorHandler{
		logger:   slog.New(slog.NewTextHandler(&output, nil)),
		interval: time.Minute,
	}

	handler.Handle(errors.New("connection refused"))
	handler.Handle(errors.New("connection refused"))
	if got := strings.Count(output.String(), "OpenTelemetry reported an error"); got != 1 {
		t.Fatalf("got %d error logs, want 1", got)
	}

	handler.mu.Lock()
	handler.lastLogged = time.Now().Add(-2 * time.Minute)
	handler.mu.Unlock()
	handler.Handle(errors.New("connection refused"))
	if !strings.Contains(output.String(), "suppressed_count=1") {
		t.Fatalf("expected suppressed error count in log: %s", output.String())
	}
}

type recordCaptureHandler struct {
	record slog.Record
}

func (h *recordCaptureHandler) Enabled(context.Context, slog.Level) bool {
	return true
}

func (h *recordCaptureHandler) Handle(_ context.Context, record slog.Record) error {
	h.record = record.Clone()
	return nil
}

func (h *recordCaptureHandler) WithAttrs([]slog.Attr) slog.Handler {
	return h
}

func (h *recordCaptureHandler) WithGroup(string) slog.Handler {
	return h
}

func TestLevelAttributeHandlerAddsLevelAttribute(t *testing.T) {
	captured := &recordCaptureHandler{}
	handler := levelAttributeHandler{Handler: captured}
	record := slog.NewRecord(time.Now(), slog.LevelWarn, "test", 0)

	if err := handler.Handle(context.Background(), record); err != nil {
		t.Fatal(err)
	}

	var level string
	captured.record.Attrs(func(attr slog.Attr) bool {
		if attr.Key == "level" {
			level = attr.Value.String()
		}
		return true
	})
	if level != "WARN" {
		t.Fatalf("got level %q, want WARN", level)
	}
	if captured.record.Level != slog.LevelWarn {
		t.Fatalf("got severity %s, want WARN", captured.record.Level)
	}
}
