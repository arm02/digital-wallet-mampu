package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RateLimit(rdb *redis.Client, rps, burst int) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := fmt.Sprintf("rl:%s", c.ClientIP())

		allowed, err := checkLimit(c.Request.Context(), rdb, key, rps, burst)
		if err != nil {
			c.Next() // fail open
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"error":   gin.H{"code": 429, "message": "rate limit exceeded"},
			})
			return
		}
		c.Next()
	}
}

var rateLimitScript = redis.NewScript(`
	local key = KEYS[1]
	local max = tonumber(ARGV[1])
	local rate = tonumber(ARGV[2])
	local now = tonumber(ARGV[3])

	local b = redis.call("HMGET", key, "tokens", "ts")
	local tokens = tonumber(b[1])
	local ts = tonumber(b[2])

	if tokens == nil then
		tokens = max
		ts = now
	end

	local elapsed = now - ts
	tokens = math.min(max, tokens + (elapsed * rate))

	if tokens >= 1 then
		tokens = tokens - 1
		redis.call("HMSET", key, "tokens", tokens, "ts", now)
		redis.call("EXPIRE", key, math.ceil(max / rate) + 1)
		return 1
	end

	redis.call("HMSET", key, "tokens", tokens, "ts", now)
	redis.call("EXPIRE", key, math.ceil(max / rate) + 1)
	return 0
`)

func checkLimit(ctx context.Context, rdb *redis.Client, key string, rps, burst int) (bool, error) {
	now := float64(time.Now().UnixMilli()) / 1000.0
	r, err := rateLimitScript.Run(ctx, rdb, []string{key}, burst, rps, now).Int()
	if err != nil {
		return false, err
	}
	return r == 1, nil
}
