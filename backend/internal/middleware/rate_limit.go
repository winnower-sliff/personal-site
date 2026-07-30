package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"personal-site/internal/pkg/response"
)

type ipEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type ipLimiter struct {
	mu    sync.Mutex
	store map[string]*ipEntry
	rps   rate.Limit
	burst int
}

func newIPLimiter(rps float64, burst int) *ipLimiter {
	l := &ipLimiter{
		store: make(map[string]*ipEntry),
		rps:   rate.Limit(rps),
		burst: burst,
	}
	go l.cleanup()
	return l
}

func (l *ipLimiter) get(ip string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.store[ip]
	if !ok {
		e = &ipEntry{limiter: rate.NewLimiter(l.rps, l.burst)}
		l.store[ip] = e
	}
	e.lastSeen = time.Now()
	return e.limiter
}

func (l *ipLimiter) cleanup() {
	for {
		time.Sleep(10 * time.Minute)
		l.mu.Lock()
		for ip, e := range l.store {
			if time.Since(e.lastSeen) > 30*time.Minute {
				delete(l.store, ip)
			}
		}
		l.mu.Unlock()
	}
}

// RateLimit 基于客户端 IP 的令牌桶限流。超限返回 429。
func RateLimit(rps float64, burst int) gin.HandlerFunc {
	limiters := newIPLimiter(rps, burst)
	return func(c *gin.Context) {
		if !limiters.get(c.ClientIP()).Allow() {
			response.Fail(c, http.StatusTooManyRequests, 429, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}
