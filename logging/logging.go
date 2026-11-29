package logging

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
)

type rateLimitedErrorHandler struct {
	mu         sync.Mutex
	logger     *slog.Logger
	interval   time.Duration
	lastLogged time.Time
	suppressed int
}

type levelAttributeHandler struct {
	slog.Handler
}

func (h levelAttributeHandler) Handle(ctx context.Context, record slog.Record) error {
	record.AddAttrs(slog.String("level", record.Level.String()))
	return h.Handler.Handle(ctx, record)
}

func (h levelAttributeHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return levelAttributeHandler{Handler: h.Handler.WithAttrs(attrs)}
}

func (h levelAttributeHandler) WithGroup(name string) slog.Handler {
	return levelAttributeHandler{Handler: h.Handler.WithGroup(name)}
}

func (h *rateLimitedErrorHandler) Handle(err error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now()
	if !h.lastLogged.IsZero() && now.Sub(h.lastLogged) < h.interval {
		h.suppressed++
		return
	}

	fields := []any{"err", err}
	if h.suppressed > 0 {
		fields = append(fields, "suppressed_count", h.suppressed)
	}
	h.logger.Warn("OpenTelemetry reported an error", fields...)
	h.lastLogged = now
	h.suppressed = 0
}

func Init(ctx context.Context) (func(context.Context) error, error) {
	logFile := os.Getenv("LOG_FILE")
	if logFile == "" {
		logFile = "logs/app.log"
	}
	if err := os.MkdirAll(filepath.Dir(logFile), 0755); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "events-api"
	}

	terminal := slog.NewTextHandler(os.Stdout, nil)
	fileHandler := slog.NewJSONHandler(file, nil)
	otelErrorLogger := slog.New(slog.NewMultiHandler(
		slog.NewTextHandler(os.Stderr, nil),
		fileHandler,
	))
	otel.SetErrorHandler(&rateLimitedErrorHandler{
		logger:   otelErrorLogger,
		interval: time.Minute,
	})

	res, err := resource.New(ctx,
		resource.WithAttributes(attribute.String("service.name", serviceName)),
	)
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}

	exporter, err := otlploghttp.New(ctx)
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}

	provider := sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
	)

	signoz := levelAttributeHandler{
		Handler: otelslog.NewHandler(serviceName, otelslog.WithLoggerProvider(provider)),
	}

	slog.SetDefault(slog.New(slog.NewMultiHandler(terminal, fileHandler, signoz)))

	return func(ctx context.Context) error {
		return errors.Join(provider.Shutdown(ctx), file.Close())
	}, nil
}
