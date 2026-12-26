package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// 1. 鉴权中间件：校验 Authorization: Bearer <API_KEY>
func apiKeyAuth(expectedKey string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"missing or invalid Authorization header"}`))
			log.Printf("REJECT %s %s -> 401 (缺少或格式错误的 Authorization 头)", r.Method, r.URL.Path)
			return
		}

		providedKey := strings.TrimPrefix(authHeader, "Bearer ")
		if subtle.ConstantTimeCompare([]byte(providedKey), []byte(expectedKey)) != 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid API key"}`))
			log.Printf("REJECT %s %s -> 401 (API Key 错误)", r.Method, r.URL.Path)
			return
		}

		next(w, r)
	}
}

// 2. 限流中间件：基于 Redis 固定窗口计数（每个 Key 每分钟最多 limit 次）
func rateLimit(rdb *redis.Client, limit int64, window time.Duration, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		redisKey := fmt.Sprintf("rate_limit:%s", apiKey)

		ctx := r.Context()
		// 计数 +1
		count, err := rdb.Incr(ctx, redisKey).Result()
		if err != nil {
			log.Printf("Redis 限流异常: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"internal rate limiter error"}`))
			return
		}

		// 如果是窗口内的第 1 次请求，设置过期时间（例如 1 分钟后自动清零）
		if count == 1 {
			rdb.Expire(ctx, redisKey, window)
		}

		// 超过阈值直接拦截，返回 429
		if count > limit {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limit exceeded, try again later"}`))
			log.Printf("LIMIT  %s %s -> 429 (当前窗口第 %d 次，超过上限 %d)", r.Method, r.URL.Path, count, limit)
			return
		}

		next(w, r)
	}
}

func main() {
	apiKey := os.Getenv("GATEWAY_API_KEY")
	if apiKey == "" {
		apiKey = "sk-my-local-key"
	}

	// 初始化 Redis 客户端并测试连通性
	rdb := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("连接 Redis 失败，请先启动 redis-server: %v", err)
	}
	log.Println("Redis 连接成功 (127.0.0.1:6379)")

	targetURL, err := url.Parse("http://127.0.0.1:11434")
	if err != nil {
		log.Fatalf("解析 Ollama 地址失败: %v", err)
	}
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// 健康检查（免鉴权、免限流）
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"ai-gateway"}`))
	})

	// 代理入口：先鉴权 -> 再限流（每分钟最多 5 次） -> 最后转发给 Ollama
	proxyHandler := func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		r.Host = targetURL.Host
		proxy.ServeHTTP(w, r)
		log.Printf("ALLOW  %s %s -> %s (耗时: %v)", r.Method, r.URL.Path, targetURL.Host, time.Since(start))
	}
	http.HandleFunc("/", apiKeyAuth(apiKey, rateLimit(rdb, 5, time.Minute, proxyHandler)))

	addr := ":8080"
	log.Printf("AI Gateway 启动成功，监听 %s，后端代理 -> %s", addr, targetURL.String())
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("网关启动失败: %v", err)
	}
}
