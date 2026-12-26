# Day 1：WSL2 开发环境与本地 LLM 推理节点搭建

## 1. 环境与硬件基线
* **宿主机系统：** Windows 11
* **开发子系统：** WSL2 + Ubuntu 26.04（已启用 `systemd`，内核 `6.18.58.1-microsoft-standard-WSL2`）
* **GPU 与驱动：** NVIDIA GeForce RTX 4060（8GB VRAM，CUDA 12.8）
* **项目工作区：** `~/ai-gateway`

## 2. 核心组件与版本验证
| 组件 | 用途 | 安装/验证结果 |
| :--- | :--- | :--- |
| **Go** | 推理网关核心开发语言 | `go1.26.8 linux/amd64` |
| **Redis** | 后续用于限流、缓存与会话管理 | `redis-cli ping` → `PONG` |
| **zstd** | Ollama 安装包解压依赖 | 已通过 `apt` 安装 |
| **Ollama** | 本地大模型推理引擎 | `0.40.26`，已识别 Nvidia GPU |
| **模型** | 网关后端推理靶机 | `qwen2.5:7b`（4.7GB，70 亿参数，已跑通对话） |
| **Git** | 版本控制 | `2.53.0` |

## 3. 今日踩坑与解决方案
* **坑 1：`wsl --install -d Ubuntu` 报 `WSL_E_DISTRO_NOT_FOUND`** — 启用 `VirtualMachinePlatform` 后需彻底重启或手动勾选 Windows 功能。
* **坑 2：Ollama 安装报 `requires zstd for extraction`** — 执行 `sudo apt-get update && sudo apt-get install -y zstd` 后重试。
* **坑 3：Windows CMD 下 `go version` 报错** — 工具链安装在 WSL2 内，需先执行 `wsl` 进入 Ubuntu 终端。

## 4. 下一步计划（Day 2）
* 使用 `curl` 验证 `http://127.0.0.1:11434` 接口连通性。
* 编写最小可运行的 Go 网关 `main.go`，实现请求转发。
