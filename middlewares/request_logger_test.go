package middlewares

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestLoggerRecordsRouteAndStatus(t *testing.T) {
	previousLogger := slog.Default()
	previousMode := gin.Mode()
	var output strings.Builder
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	gin.SetMode(gin.TestMode)
	t.Cleanup(func() {
		slog.SetDefault(previousLogger)
		gin.SetMode(previousMode)
	})

	router := gin.New()
	router.Use(RequestLogger())
	router.GET("/events/:id", func(c *gin.Context) {
		c.Status(http.StatusNotFound)
	})

	request := httptest.NewRequest(http.MethodGet, "/events/42", nil)
	router.ServeHTTP(httptest.NewRecorder(), request)

	var record map[string]any
	if err := json.Unmarshal([]byte(output.String()), &record); err != nil {
		t.Fatal(err)
	}
	if record["msg"] != "http request" ||
		record["method"] != http.MethodGet ||
		record["path"] != "/events/42" ||
		record["route"] != "/events/:id" ||
		record["status"] != float64(http.StatusNotFound) {
		t.Fatalf("unexpected request log: %#v", record)
	}
}
