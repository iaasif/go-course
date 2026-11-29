package main

import (
	"app/db"
	"app/logging"
	"app/middlewares"
	"app/routes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped with an error", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownLogs, err := logging.Init(ctx)
	if err != nil {
		return fmt.Errorf("initialize logging: %w", err)
	}

	db.InitDB()

	server := gin.New()
	server.Use(middlewares.RequestLogger(), gin.Recovery())
	routes.RegisterRoutes(server)

	srv := &http.Server{Addr: ":8081", Handler: server}
	serverErrors := make(chan error, 1)

	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
			stop()
		}
	}()

	var runErr error
	select {
	case <-ctx.Done():
		select {
		case err := <-serverErrors:
			runErr = fmt.Errorf("serve: %w", err)
		default:
		}
	case err := <-serverErrors:
		runErr = fmt.Errorf("serve: %w", err)
		slog.Error("server failed", "err", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	shutdownErr := runErr
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", "err", err)
		shutdownErr = errors.Join(shutdownErr, err)
	}
	if err := shutdownLogs(shutdownCtx); err != nil {
		slog.Error("log shutdown failed", "err", err)
		shutdownErr = errors.Join(shutdownErr, err)
	}

	return shutdownErr
}
