# 修复前故障复现（Docker）

## 项目与标准命令

本项目为 `example.com/observatory-runbook`。在包含该项目源码的目录中执行：

```bash
docker build -f benzhi.Dockerfile -t observatory-runbook-bug-007 .
docker run --rm -v "$PWD":/app -w /app observatory-runbook-bug-007 sh -c "go test -count=1 -run 'TestMissingInstrumentOptionalReturnsNotFound|TestArchiveMissingInstrumentReturnsNotFound' ./internal/catalog ./internal/archive"
```

## 环境构建与编译

实测平台为 Docker Linux arm64，镜像内 Go 版本为 Go 1.26.2。镜像构建阶段的 `go build ./...` 成功。

## 故障触发步骤

让一条已捕获观测继续引用目录中不存在的仪器，然后调用归档接口，并在容器中执行上面的定向回归命令。

## 实际错误输出

```text
--- FAIL: TestMissingInstrumentOptionalReturnsNotFound (0.00s)
    missing_instrument_optional_regression_test.go:14: error=<nil>
FAIL
FAIL	example.com/observatory-runbook/internal/catalog	0.001s
--- FAIL: TestArchiveMissingInstrumentReturnsNotFound (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered, repanicked]
[signal SIGSEGV: segmentation violation code=0x1 addr=0x10 pc=0x142eec]

goroutine 7 [running]:
testing.tRunner.func1.2({0x16d680, 0x2f8fa0})
	/usr/local/go/src/testing/testing.go:1974 +0x1a0
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1977 +0x318
panic({0x16d680?, 0x2f8fa0?})
	/usr/local/go/src/runtime/panic.go:860 +0x12c
example.com/observatory-runbook/internal/archive.InstrumentLabel(...)
	/app/internal/archive/manifest.go:22
example.com/observatory-runbook/internal/archive.(*Service).Archive(0x662a7998ef30, {0x1afd58, 0x331d20}, {0x1a016e, 0xe})
	/app/internal/archive/archive.go:45 +0x3cc
example.com/observatory-runbook/internal/archive.TestArchiveMissingInstrumentReturnsNotFound(0x662a799ea248)
	/app/internal/archive/missing_instrument_regression_test.go:23 +0x2d0
testing.tRunner(0x662a799ea248, 0x1ac7a8)
	/usr/local/go/src/testing/testing.go:2036 +0xc4
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:2101 +0x3a8
FAIL
FAIL	example.com/observatory-runbook/internal/archive	0.005s
FAIL
```

## 期望行为

缺失仪器时，归档请求应返回调用方可以处理的未找到错误，而不是返回成功或触发运行时崩溃。
