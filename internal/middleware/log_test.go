package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSanitizeHeaders_RedactsSensitiveHeaders(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer secret")
	headers.Set("Token", "jwt-token")
	headers.Set("Cookie", "a=b")
	headers.Set("Content-Type", "application/json")

	sanitized := sanitizeHeaders(headers)
	if sanitized["Authorization"] != "[REDACTED]" {
		t.Fatalf("authorization header = %q", sanitized["Authorization"])
	}
	if sanitized["Token"] != "[REDACTED]" {
		t.Fatalf("token header = %q", sanitized["Token"])
	}
	if sanitized["Cookie"] != "[REDACTED]" {
		t.Fatalf("cookie header = %q", sanitized["Cookie"])
	}
	if sanitized["Content-Type"] != "application/json" {
		t.Fatalf("content-type header = %q", sanitized["Content-Type"])
	}
}

func TestSummarizeBody_RedactsSensitiveRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader("username=admin&password=secret"))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if got := summarizeBody(ctx, []byte("username=admin&password=secret")); got != "[REDACTED]" {
		t.Fatalf("summarizeBody() = %q, want %q", got, "[REDACTED]")
	}
}

func TestSummarizeBody_TruncatesLargeNonSensitivePayloads(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/public/submissions", strings.NewReader(strings.Repeat("a", 300)))
	ctx.Request.Header.Set("Content-Type", "application/json")

	got := summarizeBody(ctx, []byte(strings.Repeat("a", 300)))
	if !strings.HasSuffix(got, "...[TRUNCATED]") {
		t.Fatalf("summarizeBody() = %q, want truncated suffix", got)
	}
}
