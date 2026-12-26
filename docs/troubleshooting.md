# 开发排错记录（Troubleshooting）

记录在开发与调试 `ai-gateway` 过程中遇到的典型环境、网络与 Git 问题及解决方案。

## 1. Go 依赖找不到（`go.mod file not found`）

- **报错现象**：
  运行 `go run main.go` 时报错：
  `no required module provides package github.com/redis/go-redis/v9: go.mod file not found in current directory or any parent directory`
- **原因分析**：
  新开 WSL 终端后默认停留在 Windows 挂载目录 `/mnt/c/Windows/System32`，未切换回项目根目录 `~/ai-gateway`，导致 `main.go` 被写入错误路径，且 Go 无法找到 `go.mod`。
- **解决方法**：
  将误写的文件移回项目目录并切换路径后重新运行：

      mv /mnt/c/Windows/System32/main.go ~/ai-gateway/main.go
      cd ~/ai-gateway
      GATEWAY_API_KEY="sk-my-secret-2026" go run main.go

---

## 2. 端口被占用（`address already in use`）

- **报错现象**：
  启动新版网关时退出，JSON 日志报错：
  `"err":"listen tcp :8080: bind: address already in use"`
- **原因分析**：
  上一阶段启动的旧版网关进程仍在后台或另一个终端窗口中运行，持续占用了 TCP `:8080` 端口。
- **解决方法**：
  切回旧终端按 `Ctrl + C` 停止进程，或在当前终端直接释放 8080 端口后重启：

      fuser -k 8080/tcp
      GATEWAY_API_KEY="sk-my-secret-2026" go run main.go

---

## 3. Git 本地已提交但未同步到远程（`ahead of 'origin/main' by 1 commit`）

- **报错现象**：
  1. 复制多行命令时粘贴粘连，出现 `git: 'pushcd' is not a git command`。
  2. 重新执行 `git add ... && git commit ... && git push` 时，提示 `nothing to commit, working tree clean` 以及 `Your branch is ahead of 'origin/main' by 1 commit`，GitHub 网页上看不到最新代码。
- **原因分析**：
  第一次执行时本地 `git commit` 已经成功，只是 `git push` 失败。第二次用 `&&` 串联执行时，`git commit` 因工作区无新改动返回非零状态码，导致短路效应，后面的 `git push` 被跳过。
- **解决方法**：
  直接单独执行推送命令，将本地领先的 commit 同步到远程仓库：

      git push

  看到 `main -> main` 后，回到 GitHub 仓库首页刷新即可确认最新代码已同步。
