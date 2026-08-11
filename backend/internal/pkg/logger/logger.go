// Package logger provides the process-wide zap logger, a mode-aware factory,
// and a request-scoped accessor that attaches the request id to every log
// line for end-to-end correlation.
package logger

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	// HeaderRequestID is the request/response header carrying the request id.
	HeaderRequestID = "X-Request-Id"
	// CtxKeyRequestID is the gin context key for the request id string.
	CtxKeyRequestID = "request_id"
	// CtxKeyLogger is the gin context key for the request-scoped *zap.Logger
	// (a child of the default logger with request_id attached).
	CtxKeyLogger = "request_logger"
)

var defaultLogger = zap.NewNop()

// SetDefault installs the process-wide logger used outside of request scope
// and as the base for request-scoped loggers created via FromCtx.
func SetDefault(l *zap.Logger) { defaultLogger = l }

// Default returns the process-wide logger.
func Default() *zap.Logger { return defaultLogger }

// New builds a zap.Logger configured for the given mode:
//   - "release": JSON encoder, ISO8601 timestamps, info level, sampled —
//     machine-friendly for container log drivers.
//   - anything else (e.g. "debug"): console encoder (no color), ISO8601
//     timestamps, development mode for friendlier stacktraces — easy to
//     read in a local terminal.
func New(mode string) (*zap.Logger, error) {
	var cfg zap.Config
	if mode == "release" {
		cfg = zap.NewProductionConfig()
		cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		cfg = zap.NewDevelopmentConfig()
		// CapitalLevelEncoder prints "INFO"/"WARN" without ANSI color codes,
		// which stays readable when piped to a file or non-TTY sink.
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	}
	return cfg.Build()
}

// FromCtx returns a request-scoped logger carrying the request_id field.
// It reads the logger injected by the RequestID middleware; if absent (e.g.
// called outside a request) it falls back to the default logger.
func FromCtx(c *gin.Context) *zap.Logger {
	if v, ok := c.Get(CtxKeyLogger); ok {
		if l, ok := v.(*zap.Logger); ok {
			return l
		}
	}
	return defaultLogger
}
