package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/ZAHNG-ship-IT/ai-gateway/config"
	"github.com/ZAHNG-ship-IT/ai-gateway/middleware"
	"github.com/ZAHNG-ship-IT/ai-gateway/proxy"
	"github.com/redis/go-redis/v9"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg := config.Load()

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		slog.Error("failed to connect redis", "addr", cfg.RedisAddr, "err", err)
		os.Exit(1)
	}
	slog.Info("redis connected", "addr", cfg.RedisAddr)

	proxyHandler, err := proxy.NewHandler(cfg.UpstreamURL)
	if err != nil {
		slog.Error("invalid upstream url", "url", cfg.UpstreamURL, "err", err)
		os.Exit(1)
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"ai-gateway"}`))
	})

	// 中间件链：鉴权 -> 限流 -> 可观测性(TTFT) -> 反向代理
	chain := middleware.APIKeyAuth(
		cfg.APIKey,
		middleware.RateLimit(
			rdb,
			cfg.RateLimit,
			cfg.RateWindow,
			middleware.Observability(proxyHandler),
		),
	)
	http.HandleFunc("/", chain)

	slog.Info("ai-gateway started", "listen", cfg.ListenAddr, "upstream", cfg.UpstreamURL)
	if err := http.ListenAndServe(cfg.ListenAddr, nil); err != nil {
		slog.Error("gateway failed to start", "err", err)
		os.Exit(1)
	}
}
