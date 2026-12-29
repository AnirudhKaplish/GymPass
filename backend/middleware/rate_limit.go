package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter limits requests per client IP to a maximum of 10 requests per minute.
// Routes that share one returned handler share one budget.
func RateLimiter() gin.HandlerFunc {
	var (
		ipRequests = make(map[string][]time.Time)
		mu         sync.Mutex
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()

		// Remove timestamps older than 1 minute
		var activeTimestamps []time.Time
		for _, t := range ipRequests[ip] {
			if now.Sub(t) < time.Minute {
				activeTimestamps = append(activeTimestamps, t)
			}
		}

		// Deny request if limit exceeded
		if len(activeTimestamps) >= 10 {
			mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests. Please try again in a minute."})
			c.Abort()
			return
		}

		// Log current request timestamp
		activeTimestamps = append(activeTimestamps, now)
		ipRequests[ip] = activeTimestamps
		mu.Unlock() // released before the handler runs, so one slow request does not hold up the rest

		c.Next()
	}
}
