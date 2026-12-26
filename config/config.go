package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ListenAddr  string
	UpstreamURL string
	RedisAddr   string
	APIKey      string
	RateLimit   int64
	RateWindow  time.Duration
}

func Load() *Config {
	return &Config{
		ListenAddr:  getEnv("GATEWAY_LISTEN_ADDR", ":8080"),
		UpstreamURL: getEnv("UPSTREAM_URL", "http://127.0.0.1:11434"),
		RedisAddr:   getEnv("REDIS_ADDR", "127.0.0.1:6379"),
		APIKey:      getEnv("GATEWAY_API_KEY", "sk-my-local-key"),
		RateLimit:   getEnvInt64("RATE_LIMIT", 5),
		RateWindow:  time.Duration(getEnvInt64("RATE_WINDOW_SEC", 60)) * time.Second,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}
