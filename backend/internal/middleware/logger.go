package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"personal-site/internal/pkg/logger"
)

// slowRequestThreshold flags requests slower than this with slow=true so
// they stand out when scanning logs.
const slowRequestThreshold = 500 * time.Millisecond

// quietPaths are high-frequency paths that would only spam the access log;
// they are logged at Debug instead of Info.
var quietPaths = map[string]struct{}{
	"/api/health": {},
}

// Logger is the access-log middleware. It logs every request through zap,
// picking the level from the response status (2xx/3xx info, 4xx warn,
// 5xx error) and tagging slow requests. The request_id field is already
// attached by the RequestID middleware via FromCtx.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", c.Request.URL.RawQuery),
			zap.String("ip", c.ClientIP()),
			zap.Int("status", status),
			zap.Int("size", c.Writer.Size()),
			zap.Duration("latency", latency),
			zap.String("ua", c.Request.UserAgent()),
		}
		if latency > slowRequestThreshold {
			fields = append(fields, zap.Bool("slow", true))
		}

		l := logger.FromCtx(c)

		if _, quiet := quietPaths[path]; quiet {
			l.Debug("request", fields...)
			return
		}

		switch {
		case status >= 500:
			l.Error("request", fields...)
		case status >= 400:
			l.Warn("request", fields...)
		default:
			l.Info("request", fields...)
		}
	}
}
