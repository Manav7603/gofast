package main

import (
	"time"

	"github.com/gin-gonic/gin"
)

// RequestLogMiddleware logs method, path, status, and duration for each request.
func RequestLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		clientIP := c.ClientIP()
		method := c.Request.Method
		c.Next()
		status := c.Writer.Status()
		Log.Info().
			Str("method", method).
			Str("path", path).
			Int("status", status).
			Str("ip", clientIP).
			Dur("ms", time.Since(start)).
			Msg("request")
	}
}
