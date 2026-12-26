# AI Gateway (`ai-gateway`)

基于 Go 标准库与 Redis 构建的高性能 **LLM 推理网关（AI Infra Serving Layer）**，专为大语言模型流式推理场景设计，支持 OpenAI 兼容协议、算力限流保护与 TTFT 首字延迟可观测性监控。

## 核心架构

    Client (curl / OpenAI SDK)
        │  HTTP :8080 (Authorization: Bearer <API_KEY>)
        ▼
    AI Gateway (Go + Docker)
        ├── /health              ──▶ 健康检查（免鉴权）
        └── /api/* & /v1/*       ──▶ [1] API Key 鉴权 (防时序攻击 ConstantTimeCompare)
                                 ──▶ [2] 算力限流 (Redis 固定窗口计数 -> 超限返回 429)
                                 ──▶ [3] AI 可观测性 (自定义 ResponseWriter 统计 TTFT + slog JSON 日志)
                                 ──▶ [4] 反向代理 (SSE 零缓冲流式透传，兼容 OpenAI /v1/chat/completions)
                                         │
                                         ▼
                                 Ollama / vLLM Upstream (:11434)

## 项目特性
- **零缓冲 SSE 流式透传**：封装 `http.Flusher` 与 `httputil.ReverseProxy`，完整支持 OpenAI `/v1/chat/completions` 与 Ollama 原生流式输出。
- **算力保护与限流**：基于 Redis 实现按 API Key 维度的请求配额控制，超限直接拦截返回 `429 Too Many Requests`，防止突发流量打爆后端 GPU 推理队列。
- **AI 专属可观测性**：通过自定义 `ttftResponseWriter` 在首字节写出瞬间打点，精准采集 **TTFT（Time to First Token）** 与端到端总耗时，结合 Go `log/slog` 输出结构化 JSON 日志（自动对 API Key 脱敏）。
- **工程化与容器化**：按 `config/`、`middleware/`、`proxy/` 模块化分层，支持环境变量配置与 Docker 多阶段构建一键部署。

## 快速启动

### 方式一：本地运行

    GATEWAY_API_KEY="sk-my-secret-2026" go run .

### 方式二：Docker Compose 一键部署

    docker compose up -d --build

## 调用示例（OpenAI 兼容接口）

    curl -N http://127.0.0.1:8080/v1/chat/completions \
      -H "Content-Type: application/json" \
      -H "Authorization: Bearer sk-my-secret-2026" \
      -d '{
        "model": "qwen2.5:7b",
        "messages": [{"role": "user", "content": "用一句话介绍 Go 语言在 AI Infra 中的优势"}],
        "stream": true
      }'

## 相关文档
- [性能压测报告](docs/benchmark.md)
- [开发排错记录](docs/troubleshooting.md)
