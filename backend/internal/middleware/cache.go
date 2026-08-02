package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Cache sets a public Cache-Control header on GET responses so browsers and
// downstream proxies can reuse them within maxAge seconds. Best suited for
// read-only, rarely-changing public endpoints.
func Cache(maxAge int) gin.HandlerFunc {
	value := fmt.Sprintf("public, max-age=%d", maxAge)
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet {
			c.Header("Cache-Control", value)
		}
		c.Next()
	}
}
