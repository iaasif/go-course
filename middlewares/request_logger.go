package middlewares

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()

		status := c.Writer.Status()
		fields := []any{
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"route", c.FullPath(),
			"status", status,
			"latency", time.Since(started),
			"client_ip", c.ClientIP(),
		}

		switch {
		case status >= 500:
			slog.ErrorContext(c.Request.Context(), "http request", fields...)
		case status >= 400:
			slog.WarnContext(c.Request.Context(), "http request", fields...)
		default:
			slog.InfoContext(c.Request.Context(), "http request", fields...)
		}
	}
}
