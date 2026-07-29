package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"personal-site/internal/config"
	"personal-site/internal/pkg/jwt"
	"personal-site/internal/pkg/response"
)

func Auth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			response.Fail(c, http.StatusUnauthorized, 401, "未登录")
			c.Abort()
			return
		}
		claims, err := jwt.Parse(cfg, strings.TrimPrefix(auth, "Bearer "))
		if err != nil {
			response.Fail(c, http.StatusUnauthorized, 401, "登录已过期")
			c.Abort()
			return
		}
		c.Set("uid", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}
