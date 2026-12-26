# 本地性能压测报告（Benchmark）

## 测试环境
- **GPU**：NVIDIA RTX 4060 (8GB VRAM)
- **OS / Runtime**：WSL2 Ubuntu + Go + Redis 7 + Ollama (`qwen2.5:7b`)
- **测试接口**：`POST /v1/chat/completions` (`stream: true`)

## 实测数据对比
| 场景 | 并发数 | 首字延迟 (TTFT) | 端到端总耗时 | 吞吐表现 / 备注 |
| :--- | :---: | :---: | :---: | :--- |
| 冷启动（首次加载模型） | 1 | ~4580 ms | ~4988 ms | 包含约 4.5s 模型权重加载耗时 (`load_duration`) |
| 热请求（模型常驻显存） | 1 | < 150 ms | ~800 ms | 生成速度约 50+ tokens/s |
| 轻量并发压测 | 3 | 150 ~ 600 ms | 3.98 ~ 4.84 s | 3/3 全部 HTTP 200，SSE 流式透传无缓冲阻塞 |

## 压测复现命令

    for i in 1 2 3; do
      curl -s -o /dev/null -w "Req $i -> HTTP %{http_code}, Total %{time_total}s\n" \
        http://127.0.0.1:8080/v1/chat/completions \
        -H "Content-Type: application/json" \
        -H "Authorization: Bearer sk-my-secret-2026" \
        -d '{"model":"qwen2.5:7b","messages":[{"role":"user","content":"用20字介绍什么是AI推理网关"}],"stream":true}' &
    done
    wait
