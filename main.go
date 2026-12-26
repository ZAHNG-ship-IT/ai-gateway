package main

import (
	"crypto/subtle"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

// apiKeyAuth 中间件：校验 Authorization: Bearer <API_KEY>
func apiKeyAuth(expectedKey string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"missing or invalid Authorization header, expected: Bearer <API_KEY>"}`))
			log.Printf("REJECT %s %s -> 401 (缺少或格式错误的 Authorization 头)", r.Method, r.URL.Path)
			return
		}

		providedKey := strings.TrimPrefix(authHeader, "Bearer ")
		// 使用 ConstantTimeCompare 防止时序攻击（比直接 == 更安全）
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

func main() {
	// 1. 从环境变量读取 API Key，未设置时使用本地开发默认值
	apiKey := os.Getenv("GATEWAY_API_KEY")
	if apiKey == "" {
		apiKey = "sk-my-local-key"
		log.Printf("提示: 未设置 GATEWAY_API_KEY 环境变量，当前使用默认本地 Key: %s", apiKey)
	}

	// 2. 解析后端 Ollama 地址并创建反向代理
	targetURL, err := url.Parse("http://127.0.0.1:11434")
	if err != nil {
		log.Fatalf("解析 Ollama 地址失败: %v", err)
	}
	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// 3. 健康检查接口（不鉴权）
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"ai-gateway"}`))
	})

	// 4. 代理接口（套上 apiKeyAuth 中间件）
	http.HandleFunc("/", apiKeyAuth(apiKey, func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		r.Host = targetURL.Host
		proxy.ServeHTTP(w, r)
		log.Printf("ALLOW %s %s -> %s (耗时: %v)", r.Method, r.URL.Path, targetURL.Host, time.Since(start))
	}))

	addr := ":8080"
	log.Printf("AI Gateway 启动成功，监听 %s，后端代理 -> %s", addr, targetURL.String())
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("网关启动失败: %v", err)
	}
}
