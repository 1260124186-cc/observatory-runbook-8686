# observatory-runbook__010 Docker 交付说明

## 项目概览
- Observatory Runbook 是一个只依赖标准库的 Go HTTP 服务，用于协调整晚观测的目标、仪器、曝光流水线和归档清单。它面向值班观测员、科研协调员与数据管理员，默认把状态保存在进程内，适合本地演示和自动化验证。
- Go module: `example.com/observatory-runbook`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/observatory
```

## Docker 构建

```bash
./build_benzhi_docker.sh observatory-runbook__010-benzhi linux/amd64
docker run --rm -it observatory-runbook__010-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `18080`
