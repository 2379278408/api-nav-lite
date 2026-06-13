package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestIPRateLimiter_BlocksAfterLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(NewIPRateLimiter("test", 2, time.Minute, nil))
	router.POST("/login", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 2; i++ {
		resp := performRateLimitRequest(router)
		if resp.Code != http.StatusOK {
			t.Fatalf("request %d status = %d", i+1, resp.Code)
		}
	}

	resp := performRateLimitRequest(router)
	if resp.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", resp.Code)
	}
}

func TestRateLimiter_CleansExpiredEntries(t *testing.T) {
	limiter := newRateLimiter("test", 1, 10*time.Millisecond, nil)
	now := time.Now()
	limiter.entries["expired:test"] = &rateLimitEntry{windowStart: now.Add(-20 * time.Millisecond), count: 1}
	limiter.entries["fresh:test"] = &rateLimitEntry{windowStart: now, count: 1}

	limiter.mu.Lock()
	limiter.cleanupExpiredLocked(now)
	limiter.mu.Unlock()

	if _, ok := limiter.entries["expired:test"]; ok {
		t.Fatalf("expired entry still present after cleanup")
	}
	if _, ok := limiter.entries["fresh:test"]; !ok {
		t.Fatalf("fresh entry removed during cleanup")
	}
}

func performRateLimitRequest(router *gin.Engine) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = "1.1.1.1:1234"
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	return resp
}
