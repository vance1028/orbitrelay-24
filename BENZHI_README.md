# BENZHI_README

## 项目说明

- 项目：vance1028/orbitrelay-24
- 项目用途：卫星地面站遥测与指令安全编排后端，使用 Go 1.26、PostgreSQL 16 和 pgx。系统提供地面站操作员登录与会话生命周期、任务与卫星链路管理、遥测接收归档、指令窗口审批、链路租约、审计事件和后台重试。
- Go 工具链：`golang:1.26`
- 前端工具链：无

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-234-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-234-arm64 linux/arm64
docker run -it benzhi-task-234-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-234-arm64:latest
```

## 题目验证命令

1. 预期退出码 1：`go test ./internal/httpapi -run ^TestGroundStationOperatorConflictKeepsItsHTTPClassification$ -count=1 -v`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
