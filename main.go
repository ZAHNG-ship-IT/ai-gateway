package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

func main() {
	targetURL, err := url.Parse("http://127.0.0.1:11434")
	if err != nil {
		log.Fatalf("解析 Ollama 地址失败: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"ai-gateway"}`))
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		r.Host = targetURL.Host
		proxy.ServeHTTP(w, r)
		log.Printf("%s %s -> %s (耗时: %v)", r.Method, r.URL.Path, targetURL.Host, time.Since(start))
	})

	addr := ":8080"
	log.Printf("AI Gateway 启动成功，监听 %s，后端代理 -> %s", addr, targetURL.String())
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("网关启动失败: %v", err)
	}
}
