package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func RateLimit(rdb *redis.Client, limit int64, window time.Duration, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		redisKey := fmt.Sprintf("rate_limit:%s", apiKey)

		ctx := r.Context()
		count, err := rdb.Incr(ctx, redisKey).Result()
		if err != nil {
			slog.Error("redis rate limit error", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"internal rate limiter error"}`))
			return
		}

		if count == 1 {
			rdb.Expire(ctx, redisKey, window)
		}

		if count > limit {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limit exceeded, try again later"}`))
			slog.Warn("rate limit exceeded", "api_key", MaskKey(apiKey), "count", count, "limit", limit, "status", 429)
			return
		}

		next(w, r)
	}
}
