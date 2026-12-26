package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// ttftResponseWriter 包装标准 ResponseWriter，用于捕获状态码和首字延迟（TTFT）
type ttftResponseWriter struct {
	http.ResponseWriter
	statusCode  int
	startTime   time.Time
	firstByteAt time.Time
	wroteHeader bool
}

func (w *ttftResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.statusCode = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *ttftResponseWriter) Write(b []byte) (int, error) {
	// 第一次写入有效数据时打点，记录首字到达时间
	if w.firstByteAt.IsZero() && len(b) > 0 {
		w.firstByteAt = time.Now()
	}
	return w.ResponseWriter.Write(b)
}

// 实现 http.Flusher 接口，确保 ReverseProxy 的 SSE 流式输出不被缓冲
func (w *ttftResponseWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// 兼容 Go 1.20+ 的 ResponseController
func (w *ttftResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// maskKey 对 API Key 脱敏，避免日志泄露明文密钥
func maskKey(key string) string {
	if len(key) <= 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

// 1. 鉴权中间件
func apiKeyAuth(expectedKey string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"missing or invalid Authorization header"}`))
			slog.Warn("request rejected", "reason", "missing_auth_header", "method", r.Method, "path", r.URL.Path, "status", 401)
			return
		}

		providedKey := strings.TrimPrefix(authHeader, "Bearer ")
		if subtle.ConstantTimeCompare([]byte(providedKey), []byte(expectedKey)) != 1 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid API key"}`))
			slog.Warn("request rejected", "reason", "invalid_api_key", "method", r.Method, "path", r.URL.Path, "status", 401)
			return
		}

		next(w, r)
	}
}

// 2. Redis 限流中间件
func rateLimit(rdb *redis.Client, limit int64, window time.Duration, next http.HandlerFunc) http.HandlerFunc {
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
			slog.Warn("rate limit exceeded", "api_key", maskKey(apiKey), "count", count, "limit", limit, "status", 429)
			return
		}

		next(w, r)
	}
}

// 3. 可观测性中间件：记录 TTFT、总耗时、状态码与脱敏 Key
func observability(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		tw := &ttftResponseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
			startTime:      start,
		}

		next(tw, r)

		totalMs := time.Since(start).Milliseconds()
		var ttftMs int64 = -1
		if !tw.firstByteAt.IsZero() {
			ttftMs = tw.firstByteAt.Sub(start).Milliseconds()
		}

		apiKey := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		slog.Info("proxy request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status", tw.statusCode,
			"api_key", maskKey(apiKey),
			"ttft_ms", ttftMs,
			"total_ms", totalMs,
		)
	}
}

func main() {
	// 初始化结构化 JSON 日志
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	apiKey := os.Getenv("GATEWAY_API_KEY")
	if apiKey == "" {
		apiKey = "sk-my-local-key"
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		slog.Error("failed to connect redis", "err", err)
		os.Exit(1)
	}
	slog.Info("redis connected", "addr", "127.0.0.1:6379")

	targetURL, err := url.Parse("http://127.0.0.1:11434")
	if err != nil {
		slog.Error("invalid ollama url", "err", err)
		os.Exit(1)
	}
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// 健康检查
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"ai-gateway"}`))
	})

	// 代理入口：鉴权 -> 限流 -> 可观测性(TTFT) -> 反向代理
	proxyHandler := func(w http.ResponseWriter, r *http.Request) {
		r.Host = targetURL.Host
		proxy.ServeHTTP(w, r)
	}
	http.HandleFunc("/", apiKeyAuth(apiKey, rateLimit(rdb, 5, time.Minute, observability(proxyHandler))))

	addr := ":8080"
	slog.Info("ai-gateway started", "listen", addr, "upstream", targetURL.String())
	if err := http.ListenAndServe(addr, nil); err != nil {
		slog.Error("gateway failed to start", "err", err)
		os.Exit(1)
	}
}
