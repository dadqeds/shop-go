package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

const RequestIDHeader = "X-Request-ID"

type requestIDKey struct{}

func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

type Failure struct {
	Stage  string
	Reason string
}

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		var bytes [16]byte
		rand.Read(bytes[:])
		id := hex.EncodeToString(bytes[:])
		ctx := context.WithValue(c.Request.Context(), requestIDKey{}, id)
		c.Request = c.Request.WithContext(ctx)
		c.Header(RequestIDHeader, id)
		c.Next()
		status := c.Writer.Status()
		level := slog.LevelInfo
		if status >= 400 {
			level = slog.LevelWarn
		}
		if status >= 500 {
			level = slog.LevelError
		}
		route := c.FullPath()
		if route == "" {
			route = "(unmatched)"
		}
		fields := []any{"request_id", id, "method", c.Request.Method, "route", route, "status", status, "duration_ms", time.Since(start).Milliseconds()}
		if failure := c.Errors.Last(); failure != nil {
			if details, ok := failure.Meta.(Failure); ok {
				fields = append(fields, "stage", details.Stage, "error", details.Reason)
			} else {
				fields = append(fields, "error", SafeError(failure.Err))
			}
		}
		slog.Log(ctx, level, "http.request", fields...)
	}
}

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if failure := recover(); failure != nil {
				ctx := c.Request.Context()
				slog.ErrorContext(ctx, "http.panic", "request_id", RequestID(ctx), "route", c.FullPath(), "panic_type", fmt.Sprintf("%T", failure), "stack", string(debug.Stack()))
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера"})
			}
		}()
		c.Next()
	}
}

// Keep driver error details, SQL inputs, and credentials out of request logs.
func SafeError(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return "postgres SQLSTATE " + pg.Code
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	return fmt.Sprintf("%T", err)
}
