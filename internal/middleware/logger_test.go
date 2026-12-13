package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestIDAndPanicLogging(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	router := gin.New()
	router.Use(LoggerMiddleware(), Recovery(), CORSMiddleware())
	router.GET("/ok", func(c *gin.Context) { c.Status(204) })
	router.GET("/panic", func(c *gin.Context) { panic("private value") })
	first := httptest.NewRecorder()
	router.ServeHTTP(first, httptest.NewRequest("GET", "/ok", nil))
	reply := httptest.NewRecorder()
	router.ServeHTTP(reply, httptest.NewRequest("GET", "/panic", nil))
	id := reply.Header().Get(RequestIDHeader)
	if reply.Code != 500 || id == "" || first.Header().Get(RequestIDHeader) == id {
		t.Fatalf("status=%d id=%q", reply.Code, id)
	}
	if reply.Header().Get("Access-Control-Expose-Headers") != RequestIDHeader {
		t.Fatal("request ID not exposed to browser")
	}
	if strings.Contains(output.String(), "private value") {
		t.Fatal("panic value leaked")
	}
	recovered, access := false, false
	for _, line := range strings.Split(strings.TrimSpace(output.String()), "\n") {
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatal(err)
		}
		if record["request_id"] != id {
			continue
		}
		recovered = recovered || record["msg"] == "http.panic" && record["stack"] != nil
		access = access || record["msg"] == "http.request" && record["status"] == float64(500)
	}
	if !recovered || !access {
		t.Fatalf("missing correlated entries: %s", output.String())
	}
}
