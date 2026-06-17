package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	v1 "api-nav/api/v1"
	"api-nav/pkg/log"
)

type rateLimitEntry struct {
	windowStart time.Time
	count       int
}

type rateLimiter struct {
	store  rateLimitStore
	limit  int
	window time.Duration
	name   string
	logger *log.Logger
}

type rateLimitStore interface {
	Allow(key string, now time.Time, limit int, window time.Duration) bool
}

func NewIPRateLimiter(name string, limit int, window time.Duration, logger *log.Logger) gin.HandlerFunc {
	return newRateLimiter(name, limit, window, newMemoryRateLimitStore(window), logger).handle
}

func newRateLimiter(name string, limit int, window time.Duration, store rateLimitStore, logger *log.Logger) *rateLimiter {
	if limit <= 0 {
		limit = 5
	}
	if window <= 0 {
		window = time.Minute
	}
	if store == nil {
		store = newMemoryRateLimitStore(window)
	}

	return &rateLimiter{
		store:  store,
		limit:  limit,
		window: window,
		name:   name,
		logger: logger,
	}
}

func (l *rateLimiter) handle(ctx *gin.Context) {
	if ctx.Request.Method == http.MethodOptions {
		ctx.Next()
		return
	}

	key := ctx.ClientIP() + ":" + l.name
	now := time.Now()
	allowed := l.store.Allow(key, now, l.limit, l.window)

	if !allowed {
		if l.logger != nil {
			l.logger.Audit(ctx, zapcore.WarnLevel, "rate_limit", "blocked",
				zap.String("audit_target_type", "middleware"),
				zap.String("limiter", l.name),
			)
		}
		v1.HandleError(ctx, http.StatusTooManyRequests, v1.ErrTooManyRequests, nil)
		ctx.Abort()
		return
	}

	ctx.Next()
}
