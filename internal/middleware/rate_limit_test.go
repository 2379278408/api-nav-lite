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
	store := newMemoryRateLimitStore(10 * time.Millisecond)
	now := time.Now()
	store.entries["expired:test"] = &rateLimitEntry{windowStart: now.Add(-20 * time.Millisecond), count: 1}
	store.entries["fresh:test"] = &rateLimitEntry{windowStart: now, count: 1}

	store.mu.Lock()
	store.cleanupExpiredLocked(now, 10*time.Millisecond)
	store.mu.Unlock()

	if _, ok := store.entries["expired:test"]; ok {
		t.Fatalf("expired entry still present after cleanup")
	}
	if _, ok := store.entries["fresh:test"]; !ok {
		t.Fatalf("fresh entry removed during cleanup")
	}
}

type allowAllRateLimitStore struct{}

func (allowAllRateLimitStore) Allow(string, time.Time, int, time.Duration) bool {
	return true
}

func TestRateLimiter_UsesCustomStore(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(newRateLimiter("custom", 1, time.Minute, allowAllRateLimitStore{}, nil).handle)
	router.POST("/login", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 3; i++ {
		resp := performRateLimitRequest(router)
		if resp.Code != http.StatusOK {
			t.Fatalf("request %d status = %d, want 200", i+1, resp.Code)
		}
	}
}

func performRateLimitRequest(router *gin.Engine) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = "1.1.1.1:1234"
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	return resp
}
