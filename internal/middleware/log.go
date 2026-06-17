package middleware

import (
	"bytes"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/duke-git/lancet/v2/cryptor"
	"github.com/duke-git/lancet/v2/random"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"api-nav/pkg/log"
)

func RequestLogMiddleware(logger *log.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// The configuration is initialized once per request
		uuid, err := random.UUIdV4()
		if err != nil {
			return
		}

		trace := cryptor.Md5String(uuid)
		logger.WithValue(ctx, zap.String("trace", trace))
		logger.WithValue(ctx, zap.String("request_method", ctx.Request.Method))
		logger.WithValue(ctx, zap.Any("request_headers", sanitizeHeaders(ctx.Request.Header)))
		logger.WithValue(ctx, zap.String("request_url", ctx.Request.URL.String()))

		if ctx.Request.Body != nil {
			bodyBytes, _ := ctx.GetRawData()
			ctx.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			logger.WithValue(ctx, zap.String("request_params", summarizeBody(ctx, bodyBytes)))
		}

		logger.WithContext(ctx).Info("Request")
		ctx.Next()
	}
}

func ResponseLogMiddleware(logger *log.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: ctx.Writer}
		ctx.Writer = blw
		startTime := time.Now()
		ctx.Next()
		duration := time.Since(startTime).String()
		logger.WithContext(ctx).Info(
			"Response",
			zap.Int("status", ctx.Writer.Status()),
			zap.Int("response_bytes", blw.body.Len()),
			zap.Any("time", duration),
		)
	}
}

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func sanitizeHeaders(headers http.Header) map[string]string {
	if len(headers) == 0 {
		return map[string]string{}
	}
	sanitized := make(map[string]string, len(headers))
	for key, values := range headers {
		if !isAllowedHeader(key) {
			continue
		}
		if isSensitiveHeader(key) {
			sanitized[key] = "[REDACTED]"
			continue
		}
		sanitized[key] = strings.Join(values, ",")
	}
	return sanitized
}

func summarizeBody(ctx *gin.Context, body []byte) string {
	if len(body) == 0 {
		return ""
	}
	if containsSensitiveBody(ctx) {
		return "[REDACTED]"
	}
	const maxLoggedBodyBytes = 256
	if len(body) > maxLoggedBodyBytes {
		return string(body[:maxLoggedBodyBytes]) + "...[TRUNCATED]"
	}
	return string(body)
}

func containsSensitiveBody(ctx *gin.Context) bool {
	if ctx == nil || ctx.Request == nil || ctx.Request.URL == nil {
		return false
	}
	path := strings.ToLower(ctx.Request.URL.Path)
	if strings.Contains(path, "login") || strings.Contains(path, "password") {
		return true
	}
	contentType := strings.ToLower(ctx.ContentType())
	return strings.Contains(contentType, "multipart/form-data")
}

func isSensitiveHeader(key string) bool {
	normalized := http.CanonicalHeaderKey(strings.TrimSpace(key))
	sensitiveHeaders := []string{"Authorization", "Cookie", "Set-Cookie", "Token", "X-Api-Key"}
	idx := sort.SearchStrings(sensitiveHeaders, normalized)
	return idx < len(sensitiveHeaders) && sensitiveHeaders[idx] == normalized
}

func isAllowedHeader(key string) bool {
	normalized := http.CanonicalHeaderKey(strings.TrimSpace(key))
	allowedHeaders := []string{"Accept", "Content-Type", "Origin", "Referer", "User-Agent", "X-Forwarded-For", "X-Forwarded-Proto"}
	idx := sort.SearchStrings(allowedHeaders, normalized)
	return idx < len(allowedHeaders) && allowedHeaders[idx] == normalized
}
