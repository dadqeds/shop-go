package handler

import (
	"errors"
	"net/http"
	"shop/internal/middleware"
	"shop/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

func fail(c *gin.Context, status int, stage string, err error) {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		status = http.StatusInternalServerError
	}
	message := err.Error()
	reason := message
	if status >= 500 {
		message = "внутренняя ошибка сервера"
		reason = middleware.SafeError(err)
	}
	c.Error(err).SetMeta(middleware.Failure{Stage: stage, Reason: reason})
	c.JSON(status, gin.H{"error": message})
}

func reject(c *gin.Context, status int, stage, message string) {
	fail(c, status, stage, errors.New(message))
}

func orderFailure(c *gin.Context, stage string, err error) {
	var failure repository.OrderError
	if errors.As(err, &failure) {
		fail(c, http.StatusBadRequest, stage, err)
		return
	}
	fail(c, http.StatusInternalServerError, stage, err)
}
