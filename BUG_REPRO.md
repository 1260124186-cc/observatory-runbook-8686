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
连续两次向创建观测入口提交相同编号、相同目标和仪器的请求。

## 实际错误输出
```text
request 1 status=201 body={"id":"same","target_id":"t","instrument_id":"i","state":"planned"}
want=409
```

## 期望行为
第二次提交应返回冲突状态，第一次保存的观测内容必须保持不变。
