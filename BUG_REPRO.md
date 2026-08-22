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
保存一条含有 red 和 blue 两个曝光的观测，读取返回对象后把第一个曝光的筛选条件改为 `changed`，再次读取同一观测。

## 实际错误输出
```text
stored exposure was mutated: {ID:e1 Filter:changed DurationMS:5 Checksum: Calibrated:false Quality:}
```

## 期望行为
读取调用方只能修改自己的副本；再次读取时仍应获得保存时的 red 和 blue 曝光配置。
