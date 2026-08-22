# 修复前故障复现（Docker）

## 项目与标准命令
当前平台为 `linux/arm64`。使用 `golang:1.26.2` 构建镜像后，容器内执行 `go build ./...` 成功。

## 环境构建与编译
实际执行镜像构建并在容器内运行：
```text
go version
go build ./...
```
输出：
```text
go version go1.26.2 linux/arm64
```
`go build ./...` 退出码为 0。

## 故障触发步骤
将观测执行的 worker 配置设为 `0`，提交一条处于 ready 状态且包含曝光的观测执行；等待 300ms 观察执行是否完成。

## 实际错误输出
```text
execution blocked with zero workers
```

## 期望行为
非法的并发配置应立即被拒绝或回退到安全值，执行不能无限等待；正常 worker 配置的观测仍应完成。
