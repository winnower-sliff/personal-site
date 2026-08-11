package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"personal-site/internal/pkg/logger"
)

// RequestID ensures every request carries a unique id for log correlation.
// It honors an incoming X-Request-Id header (forwarded by nginx/upstream) and
// otherwise generates a 16-byte hex id. The id is stored in the gin context,
// mirrored on the response header, and used to derive a request-scoped logger
// so every downstream log line can be tied back to this request.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(logger.HeaderRequestID)
		if rid == "" {
			rid = newRequestID()
		}
		c.Set(logger.CtxKeyRequestID, rid)
		c.Header(logger.HeaderRequestID, rid)

		// Pre-attach request_id so FromCtx callers don't each re-With it.
		c.Set(logger.CtxKeyLogger, logger.Default().With(zap.String("request_id", rid)))

		c.Next()
	}
}

// newRequestID returns 32 hex chars from crypto/rand. On the (practically
// impossible) read failure it returns a fixed placeholder so callers never
// get an empty id.
func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "00000000000000000000000000000000"
	}
	return hex.EncodeToString(b[:])
}
