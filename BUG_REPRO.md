# 修复前故障复现（Docker）

## 项目与标准命令

本项目为 `example.com/observatory-runbook`。在包含该项目源码的目录中执行：

```bash
docker build -f benzhi.Dockerfile -t observatory-runbook-bug-006 .
docker run --rm -v "$PWD":/app -w /app observatory-runbook-bug-006 sh -c "go test -count=1 -run 'TestMissingTargetErrorIdentity|TestSchedulePreservesMissingTargetCause' ./internal/catalog ./internal/schedule"
```

## 环境构建与编译

实测平台为 Docker Linux arm64，镜像内 Go 版本为 Go 1.26.2。镜像构建阶段的 `go build ./...` 成功。

## 故障触发步骤

使用不存在的目标编号提交观测创建请求，然后在容器中执行上面的定向回归命令。

## 实际错误输出

```text
--- FAIL: TestMissingTargetErrorIdentity (0.00s)
    missing_target_identity_regression_test.go:14: error=resolve target absent: observatory entity not found
FAIL
FAIL	example.com/observatory-runbook/internal/catalog	0.003s
--- FAIL: TestSchedulePreservesMissingTargetCause (0.00s)
    missing_target_identity_regression_test.go:21: error=schedule target check failed: resolve target absent: observatory entity not found
FAIL
FAIL	example.com/observatory-runbook/internal/schedule	0.004s
FAIL
```

## 期望行为

请求失败时，上层应能识别这是“目标不存在”，并使用可识别的错误原因进行处理，而不是只能依赖错误文本。
