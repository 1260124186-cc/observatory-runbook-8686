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
取消正在执行的观测上下文后，立即检查曝光事件记录和已完成进度。

## 实际错误输出
```text
events after cancellation=1
canceled work was counted as complete: 1/1
```

## 期望行为
取消后不应再写入曝光事件，也不应把取消的工作计入完成进度。
