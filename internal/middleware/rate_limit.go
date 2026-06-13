package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	v1 "api-nav/api/v1"
	"api-nav/pkg/log"
)

type rateLimitEntry struct {
	windowStart time.Time
	count       int
}

type rateLimiter struct {
	mu              sync.Mutex
	entries         map[string]*rateLimitEntry
	limit           int
	window          time.Duration
	name            string
	logger          *log.Logger
	lastCleanup     time.Time
	cleanupInterval time.Duration
}

func NewIPRateLimiter(name string, limit int, window time.Duration, logger *log.Logger) gin.HandlerFunc {
	return newRateLimiter(name, limit, window, logger).handle
}

func newRateLimiter(name string, limit int, window time.Duration, logger *log.Logger) *rateLimiter {
	if limit <= 0 {
		limit = 5
	}
	if window <= 0 {
		window = time.Minute
	}

	return &rateLimiter{
		entries:         make(map[string]*rateLimitEntry),
		limit:           limit,
		window:          window,
		name:            name,
		logger:          logger,
		cleanupInterval: window,
	}
}

func (l *rateLimiter) handle(ctx *gin.Context) {
	if ctx.Request.Method == http.MethodOptions {
		ctx.Next()
		return
	}

	key := ctx.ClientIP() + ":" + l.name
	now := time.Now()

	l.mu.Lock()
	if l.shouldCleanup(now) {
		l.cleanupExpiredLocked(now)
	}
	entry, ok := l.entries[key]
	if !ok || now.Sub(entry.windowStart) >= l.window {
		entry = &rateLimitEntry{windowStart: now, count: 0}
		l.entries[key] = entry
	}
	entry.count++
	allowed := entry.count <= l.limit
	l.mu.Unlock()

	if !allowed {
		if l.logger != nil {
			l.logger.Warn("rate limit exceeded",
				zap.String("limiter", l.name),
				zap.String("client_ip", ctx.ClientIP()),
				zap.String("method", ctx.Request.Method),
				zap.String("path", ctx.FullPath()),
			)
		}
		v1.HandleError(ctx, http.StatusTooManyRequests, v1.ErrTooManyRequests, nil)
		ctx.Abort()
		return
	}

	ctx.Next()
}

func (l *rateLimiter) shouldCleanup(now time.Time) bool {
	if l.cleanupInterval <= 0 {
		return false
	}
	return l.lastCleanup.IsZero() || now.Sub(l.lastCleanup) >= l.cleanupInterval
}

func (l *rateLimiter) cleanupExpiredLocked(now time.Time) {
	for key, entry := range l.entries {
		if now.Sub(entry.windowStart) >= l.window {
			delete(l.entries, key)
		}
	}
	l.lastCleanup = now
}
