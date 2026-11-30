// Package ratelimit implements a Redis-backed fixed-window rate limiter.
package ratelimit

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// The script is atomic: INCR and the first-hit PEXPIRE can never be split,
// so a key without a TTL (which would block a client forever) cannot exist.
var script = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
local ttl = redis.call('PTTL', KEYS[1])
return {n, ttl}
`)

type Limiter struct{ rdb *redis.Client }

func New(rdb *redis.Client) *Limiter { return &Limiter{rdb: rdb} }

// Allow records one hit for key and reports whether it is within limit.
// It fails open if Redis is unavailable so an outage does not lock everyone out.
func (l *Limiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, time.Duration) {
	res, err := script.Run(ctx, l.rdb, []string{"rl:" + key}, window.Milliseconds()).Int64Slice()
	if err != nil || len(res) != 2 {
		log.Printf("ratelimit: redis error (failing open): %v", err)
		return true, 0
	}
	if res[0] > int64(limit) {
		return false, time.Duration(res[1]) * time.Millisecond
	}
	return true, 0
}

// Middleware limits requests per client IP under the given bucket name.
func (l *Limiter) Middleware(bucket string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, retry := l.Allow(c.Request.Context(), bucket+":"+c.ClientIP(), limit, window)
		if !ok {
			Reject(c, retry)
			return
		}
		c.Next()
	}
}

func Reject(c *gin.Context, retry time.Duration) {
	secs := int(retry.Seconds()) + 1
	c.Header("Retry-After", strconv.Itoa(secs))
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many requests, try again in " + strconv.Itoa(secs) + "s"})
}
