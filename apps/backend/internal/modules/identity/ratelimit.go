package identity

import (
	"mini-erp/backend/internal/platform/response"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Single-process limiter: deploy one API replica; add shared storage before scaling.
func rateLimit() gin.HandlerFunc {
	var mu sync.Mutex
	type bucket struct {
		count int
		until time.Time
	}
	clients := map[string]bucket{}
	return func(c *gin.Context) {
		mu.Lock()
		now := time.Now()
		for key, b := range clients {
			if now.After(b.until) {
				delete(clients, key)
			}
		}
		key := c.ClientIP()
		b := clients[key]
		if b.until.IsZero() {
			b.until = now.Add(time.Minute)
		}
		b.count++
		clients[key] = b
		mu.Unlock()
		if b.count > 30 {
			c.Header("Retry-After", "60")
			response.Error(c, 429, "Terlalu banyak percobaan", nil)
			return
		}
		c.Next()
	}
}
