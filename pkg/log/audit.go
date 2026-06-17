package log

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func (l *Logger) Audit(ctx *gin.Context, level zapcore.Level, action, outcome string, fields ...zap.Field) {
	if l == nil || l.Logger == nil || ctx == nil || ctx.Request == nil {
		return
	}
	baseFields := []zap.Field{
		zap.String("audit_action", action),
		zap.String("audit_outcome", outcome),
		zap.String("client_ip", ctx.ClientIP()),
		zap.String("path", ctx.FullPath()),
		zap.String("method", ctx.Request.Method),
	}
	baseFields = append(baseFields, fields...)
	logger := l.WithContext(ctx)
	switch level {
	case zapcore.WarnLevel:
		logger.Warn("audit", baseFields...)
	case zapcore.ErrorLevel:
		logger.Error("audit", baseFields...)
	default:
		logger.Info("audit", baseFields...)
	}
}
