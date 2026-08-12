package app

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// perKeyLimiter holds a rate limiter per key (IP or user ID).
type perKeyLimiter struct {
	mu       sync.Mutex
	limiters map[string]*entry
	r        rate.Limit
	burst    int
}

type entry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func newPerKeyLimiter(r rate.Limit, burst int) *perKeyLimiter {
	l := &perKeyLimiter{limiters: make(map[string]*entry), r: r, burst: burst}
	go l.cleanup()
	return l
}

func (l *perKeyLimiter) get(key string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.limiters[key]
	if !ok {
		e = &entry{limiter: rate.NewLimiter(l.r, l.burst)}
		l.limiters[key] = e
	}
	e.lastSeen = time.Now()
	return e.limiter
}

func (l *perKeyLimiter) cleanup() {
	for range time.Tick(5 * time.Minute) {
		l.mu.Lock()
		for k, e := range l.limiters {
			if time.Since(e.lastSeen) > 10*time.Minute {
				delete(l.limiters, k)
			}
		}
		l.mu.Unlock()
	}
}

// RateLimitMiddleware limits requests per remote IP.
// r = requests per second, burst = max burst size.
func RateLimitMiddleware(r rate.Limit, burst int) gin.HandlerFunc {
	limiter := newPerKeyLimiter(r, burst)
	return func(c *gin.Context) {
		key := c.ClientIP()
		if !limiter.get(key).Allow() {
			reqID, _ := c.Get("request_id")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": gin.H{
					"code":       "rate_limited",
					"message":    "Too many requests. Please slow down.",
					"request_id": reqID,
				},
			})
			return
		}
		c.Next()
	}
}

// SecurityHeadersMiddleware sets standard security headers on every response.
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Cache-Control", "no-store")
		c.Next()
	}
}
