package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"personal-site/internal/pkg/logger"
	"personal-site/internal/pkg/response"
)

// Recovery catches panics, logs them (with stacktrace) through zap under the
// request's id, and returns a clean 500 JSON error. It replaces gin's default
// Recovery so panics share the same structured format as the rest of the logs
// instead of dumping a plaintext stack to stderr.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logger.FromCtx(c).Error("panic recovered",
					zap.Any("error", r),
					zap.ByteString("stack", debug.Stack()),
				)
				response.Fail(c, http.StatusInternalServerError, 500, "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}
