package middleware

import (
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := uuid.New()

		c.Set("request_id", reqID)

		c.Next()
	}
}

func RecoveryMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			reqID, _ := c.Get("request_id")
			if err := recover(); err != nil {
				logger.Error(
					"Panic occured",
					"request_id", reqID,
					"error", err,
					"stack", debug.Stack(),
					"path", c.Request.URL.Path,
				)

				c.AbortWithStatusJSON(500, gin.H{
					"error": "Internal Server Error",
				})
			}
		}()

		c.Next()
	}
}

func LoggerMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID, _ := c.Get("request_id")
		start := time.Now()

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		logger.Info("HTTP-Request",
			"request_id", reqID,
			"method", c.Request.Method,
			"status", status,
			"path", c.Request.URL.Path,
			"ip", c.ClientIP(),
			"latency", latency,
			"user_agent", c.Request.UserAgent(),
		)

	}
}
