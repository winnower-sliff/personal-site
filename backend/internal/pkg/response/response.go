package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"personal-site/internal/pkg/logger"
)

type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: "ok", Data: data})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Body{Code: 0, Message: "created", Data: data})
}

func Fail(c *gin.Context, status, code int, msg string) {
	logFailure(c, status, code, msg)
	c.JSON(status, Body{Code: code, Message: msg})
}

func FailWithData(c *gin.Context, status, code int, msg string, data interface{}) {
	logFailure(c, status, code, msg)
	c.JSON(status, Body{Code: code, Message: msg, Data: data})
}

// logFailure records non-2xx responses through zap so server-side errors and
// warnings are never silently swallowed. 4xx -> warn, 5xx -> error. The
// request_id field is attached by FromCtx, tying this line to the matching
// access-log entry. Note: data is intentionally NOT logged to avoid leaking
// potentially sensitive payload (tokens, user input) into logs.
func logFailure(c *gin.Context, status, code int, msg string) {
	f := []zap.Field{
		zap.Int("status", status),
		zap.Int("code", code),
		zap.String("msg", msg),
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
	}
	if status >= 500 {
		logger.FromCtx(c).Error("response", f...)
	} else if status >= 400 {
		logger.FromCtx(c).Warn("response", f...)
	}
}
