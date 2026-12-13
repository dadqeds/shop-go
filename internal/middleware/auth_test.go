package middleware

import (
	"net/http"
	"net/http/httptest"
	"shop/internal/model"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestAdminAccessUsesCurrentRole(t *testing.T) {
	const secret = "test signing key"
	user := model.User{ID: 1, Role: model.RoleAdmin}
	router := gin.New()
	router.GET("/admin", AuthMiddleware(secret, func(id int64) (*model.User, error) {
		if id != user.ID {
			return nil, nil
		}
		return &user, nil
	}), AdminMiddleware(), func(c *gin.Context) { c.Status(http.StatusOK) })

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, model.Claims{
		UserID: user.ID, Role: model.RoleClient,
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
	})
	value, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	for _, check := range []struct {
		role model.Role
		want int
	}{{model.RoleAdmin, http.StatusOK}, {model.RoleClient, http.StatusForbidden}} {
		user.Role = check.role
		request := httptest.NewRequest(http.MethodGet, "/admin", nil)
		request.Header.Set("Authorization", "Bearer "+value)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != check.want {
			t.Errorf("current role %s: got %d, want %d", check.role, response.Code, check.want)
		}
	}
}
