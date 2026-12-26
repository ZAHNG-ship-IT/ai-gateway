# AI Gateway

基于 Go + Redis + Ollama 构建的本地大模型推理网关，提供统一的 API 转发、流式响应透传、鉴权与后续限流/监控能力。

## 架构概览

Client (curl / App)
    │  HTTP :8080 (Authorization: Bearer <API_KEY>)
    ▼
AI Gateway (Go)
    ├── /health  ──▶ 健康检查（免鉴权）
    └── /*       ──▶ apiKeyAuth 中间件 ──▶ ReverseProxy ──▶ Ollama (:11434 / qwen2.5:7b)

## 技术栈与环境

- 开发环境：Windows 11 + WSL2 (Ubuntu 26.04)
- GPU：NVIDIA GeForce RTX 4060 (8GB VRAM)
- 后端语言：Go go1.26.x（纯标准库）
- 本地模型：Ollama 0.40.26 + qwen2.5:7b
- 缓存/限流（规划中）：Redis

## 快速启动

    GATEWAY_API_KEY="sk-my-secret-2026" go run main.go

## 接口测试

健康检查（免鉴权）：

    curl [http://127.0.0.1:8080/health](http://127.0.0.1:8080/health)

未带 Key 测试（预期返回 401）：

    curl -i [http://127.0.0.1:8080/api/generate](http://127.0.0.1:8080/api/generate) -d '{"model":"qwen2.5:7b","prompt":"hi","stream":false}'

流式对话调用：

    curl -N [http://127.0.0.1:8080/api/generate](http://127.0.0.1:8080/api/generate) \
      -H "Authorization: Bearer sk-my-secret-2026" \
      -d '{"model":"qwen2.5:7b","prompt":"用一句话介绍 API 网关","stream":true}'

## 项目进度

- [x] Day 1：WSL2 环境搭建、Go / Redis / Ollama (qwen2.5:7b) 部署与验证
- [x] Day 2：初始化 Go 模块，完成最小反向代理网关与流式响应转发
- [x] 鉴权中间件：基于环境变量的 Authorization: Bearer <API_KEY> 校验
- [ ] 下一步：接入 Redis 实现请求限流与监控
