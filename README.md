# Observatory Runbook

Observatory Runbook 是一个只依赖标准库的 Go HTTP 服务，用于协调整晚观测的目标、仪器、曝光流水线和归档清单。它面向值班观测员、科研协调员与数据管理员，默认把状态保存在进程内，适合本地演示和自动化验证。

## 目录
- `cmd/observatory`：服务入口。
- `internal/model`：目标、仪器、观测和归档实体。
- `internal/catalog`：目标与仪器档案。
- `internal/schedule`：观测窗口和状态流转。
- `internal/pipeline`：曝光采集、校准和质量检查。
- `internal/archive`：归档清单生成。
- `internal/api`：HTTP 路由与 JSON 编解码。
- `internal/store`：并发安全的内存存储。
- `internal/config`、`internal/app`、`internal/telemetry`：配置、组装和运行时事件。

## 运行
```bash
go run ./cmd/observatory
```
默认监听 `127.0.0.1:18080`，可用 `OBSERVATORY_ADDR` 修改。

## 验证
```bash
go build ./...
go test ./...
```
健康检查为 `GET /healthz`。核心 API 为目标/仪器注册、观测创建、准备、执行、归档和状态查询。
