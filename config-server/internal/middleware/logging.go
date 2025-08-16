package middleware

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RequestLogger creates a middleware that logs HTTP requests with optional headers
func RequestLogger(logger *zap.Logger) gin.HandlerFunc {
	return RequestLoggerWithHeaders(logger, []string{"X-Client-Metadata", "Authorization"})
}

// RequestLoggerWithHeaders creates a middleware that logs HTTP requests with specified headers
func RequestLoggerWithHeaders(logger *zap.Logger, headerKeys []string) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// Extract specified headers
		headers := make(map[string]string)
		for key, values := range param.Request.Header {
			// Check if this header should be logged
			for _, headerKey := range headerKeys {
				if key == headerKey && len(values) > 0 {
					headers[key] = values[0] // Take first value if multiple
					break
				}
			}
		}

		// Only log headers if there are any to log
		if len(headers) > 0 {
			logger.Info("HTTP Request",
				zap.String("method", param.Method),
				zap.String("path", param.Path),
				zap.Int("status", param.StatusCode),
				zap.Duration("latency", param.Latency),
				zap.String("client_ip", param.ClientIP),
				zap.String("user_agent", param.Request.UserAgent()),
				zap.Any("headers", headers),
			)
		} else {
			logger.Info("HTTP Request",
				zap.String("method", param.Method),
				zap.String("path", param.Path),
				zap.Int("status", param.StatusCode),
				zap.Duration("latency", param.Latency),
				zap.String("client_ip", param.ClientIP),
				zap.String("user_agent", param.Request.UserAgent()),
			)
		}
		return ""
	})
}
