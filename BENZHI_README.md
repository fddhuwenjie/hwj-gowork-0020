# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0020`
- 项目名称：古建瓦件修配登记服务
- 项目说明：古建瓦件修配登记服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0020:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0020:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0020:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 古建瓦件修配登记服务

## 项目简介

本项目是一个基于 Go 标准库的 HTTP JSON API 服务，用于登记古建瓦件、记录病害、建立修配批次、分配修配人员、记录工序完成情况，并支持查询等待验收的瓦件。所有数据保存在内存中，适合作为演示或小型应用。

## 功能特性

- 瓦件与病害登记
- 修配批次管理（创建、添加瓦件、关闭）
- 工序流转：清理 → 补配 → 养护 → 验收
- 验收不合格自动回到补配阶段，并保留历史记录
- 同一瓦件不能同时存在于两个未结束批次
- 批次关闭前必须所有瓦件验收合格
- 标准库 HTTP JSON 接口，无外部依赖

## 目录结构

```
.
├── cmd/
│   └── server/
│       └── main.go          # 服务入口
├── internal/
│   ├── domain/             # 领域模型与业务逻辑
│   │   ├── errors.go
│   │   ├── models.go
│   │   ├── service.go
│   │   └── service_test.go
│   ├── storage/            # 内存存储实现
│   │   ├── memory.go
│   │   └── memory_test.go
│   └── httpapi/            # HTTP 接口层
│       ├── server.go
│       ├── handlers.go
│       └── handlers_test.go
├── go.mod
├── README.md
├── Dockerfile               # 环境已有
├── benzhi.Dockerfile        # 环境已有
├── .dockerignore            # 环境已有
├── build_docker.sh          # 环境已有
├── build_benzhi_docker.sh   # 环境已有
└── BENZHI_README.md         # 环境已有
```

## 快速开始

### 本地运行

```bash
go run ./cmd/server
```

服务默认监听 `:8080`。

### 运行测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## API 说明

所有接口均返回 JSON，请求体使用 JSON。

### 创建瓦件

`POST /tiles`

请求体：
```json
{
  "name": "檐角兽头瓦",
  "location": "东配殿正脊东端"
}
```

响应：201 Created，返回瓦件对象。

### 记录病害

`POST /defects`

请求体：
```json
{
  "tile_id": 1,
  "description": "表面风化，局部破损"
}
```

响应：201 Created，返回病害对象。

### 创建批次

`POST /batches`

请求体：
```json
{
  "name": "春季修缮批次",
  "worker_ids": [1, 2]
}
```

响应：201 Created，返回批次对象。

### 添加瓦件到批次

`POST /batches/{batch_id}/tiles`

请求体：
```json
{
  "tile_ids": [1, 2]
}
```

响应：200 OK，返回更新后的批次。

### 记录工序完成

`POST /batches/{batch_id}/process`

请求体：
```json
{
  "tile_id": 1,
  "step": "cleaning", // 或 repair、maintenance、acceptance
  "result": "success", // 或 failure（仅 acceptance 可失败）
  "note": "清理完成"
}
```

响应：200 OK，返回工序记录。

### 查询等待验收的瓦件

`GET /batches/{batch_id}/pending`

响应：200 OK，返回瓦件 ID 列表。

### 关闭批次

`POST /batches/{batch_id}/close`

响应：200 OK 或 400 错误（若存在未验收合格的瓦件）。

### 创建人员

`POST /workers`

请求体：
```json
{
  "name": "张师傅"
}
```

响应：201 Created，返回人员对象。

## 业务规则

- **工序顺序**：每个瓦件在批次内必须按清理、补配、养护、验收的顺序完成。若验收不合格，则回到补配阶段，需重新完成补配、养护、验收。
- **重复分配**：一个瓦件若已存在于未结束的批次中，则不能被添加到其他批次。
- **返工记录**：验收失败会记录一条失败记录，并将状态重置为待补配，之前的工序记录全部保留。
- **批次关闭**：只有批次内所有瓦件均验收合格后，批次才能关闭。

## 容器部署

项目已包含 Dockerfile、benzhi.Dockerfile、.dockerignore 以及构建脚本。

构建 linux/amd64 镜像：
```bash
./build_docker.sh
```

构建 linux/arm64 镜像：
```bash
./build_benzhi_docker.sh
```

运行容器：
```bash
docker run -p 8080:8080 <image_name>
```

## 环境要求

- Go 1.21+（实际测试使用 go1.26.5，GOTOOLCHAIN=local）
- Linux amd64 / arm64
- 无外部依赖

## 许可

本项目仅用于演示目的。
