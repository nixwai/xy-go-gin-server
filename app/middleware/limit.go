package middleware

import (
	"net"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

type rateEntry struct {
	count int
	until time.Time
}

// RateLimit restricts each remote IP to a fixed window starting with its first request.
func RateLimit(ttl time.Duration, limit int, clock func() time.Time) gin.HandlerFunc {
	var mu sync.Mutex
	entries := make(map[string]rateEntry)
	var lastCleanup time.Time
	return func(c *gin.Context) {
		now := clock()
		ip := remoteIP(c.Request.RemoteAddr)
		mu.Lock()
		if now.Sub(lastCleanup) >= time.Minute {
			for key, item := range entries {
				if !item.until.After(now) {
					delete(entries, key)
				}
			}
			lastCleanup = now
		}
		entry := entries[ip]
		if !entry.until.After(now) {
			entry = rateEntry{until: now.Add(ttl)}
		}
		if entry.count < limit {
			entry.count++
			entries[ip] = entry
			mu.Unlock()
			c.Next()
			return
		}
		mu.Unlock()
		response.Fail(c, response.New(response.CodeTooManyRequests, "请求过于频繁，请稍后重试"))
		c.Abort()
	}
}

func remoteIP(address string) string {
	if host, _, err := net.SplitHostPort(address); err == nil {
		return host
	}
	if net.ParseIP(address) != nil {
		return address
	}
	return "unknown"
}
