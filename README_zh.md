<div align="center">
  <a href="https://github.com/jd-opensource/joylive-control-plane">
    <img alt="JoyLive Logo" width="188" src="https://img.shields.io/badge/JoyLive-Control--Plane-blue">
  </a>
  <br>
  <br>

[![license](https://img.shields.io/github/license/jd-opensource/joylive-control-plane.svg)](LICENSE)

  <h1>JoyLive-Control-Plane</h1>
</div>

> [English](README.md)

## 介绍

[joylive-agent](https://github.com/jd-opensource/joylive-agent) 的微服务治理控制面结构服务，提供流量路由、限流、熔断、故障注入、负载均衡和泳道流量隔离策略的集中式策略动态获取服务。

## 项目结构

本项目采用基于 Google Wire 的依赖注入清洁架构：

- **语言**: Go 1.23
- **HTTP 框架**: Gin
- **gRPC**: gRPC
- **ORM**: GORM（支持 MySQL、PostgreSQL、SQLite、OpenGauss）
- **依赖注入**: Google Wire
- **配置管理**: Viper
- **日志**: Zap

```
joylive-control-plane/
├── cmd/               # 应用入口
│   └── server/        # 服务入口 + Wire DI
├── internal/          # 核心业务逻辑
│   ├── handler/       # HTTP 请求处理器
│   ├── service/       # 业务逻辑层
│   ├── repository/    # 数据访问层 (GORM)
│   ├── model/         # 领域模型和 DTO
│   ├── middleware/     # CORS、JWT、日志、签名
│   └── server/        # HTTP/gRPC 服务、定时任务
├── pkg/               # 公共工具包
├── api/               # API 响应类型和错误定义
├── config/            # YAML 配置文件
├── deploy/            # Docker、docker-compose、K8s 部署
├── docs/              # Swagger 文档
├── test/              # 单元测试和 Mock
├── web/               # 前端占位
├── Makefile           # 构建脚本
└── Dockerfile         # Docker 构建配置
```

## 快速开始

### 本地开发

#### 1. 前置条件

确保已安装以下工具：

- Go 1.23+
- MySQL 5.7+（或 PostgreSQL / SQLite / OpenGauss）
- Redis 6.0+

#### 2. 启动依赖服务

```bash
# 通过 Docker Compose 启动 MySQL 和 Redis
cd deploy/docker-compose
docker-compose up -d
```

#### 3. 配置

配置文件位于 `config/` 目录。默认 `local.yml` 连接：

- MySQL: `127.0.0.1:3380`（数据库: `joylive`）
- Redis: `127.0.0.1:6350`
- HTTP: `0.0.0.0:8000`
- gRPC: `0.0.0.0:20325`

可通过环境变量覆盖：

```bash
export APP_CONF=config/local.yml  # 配置文件路径
export DB_TYPE=mysql              # 数据库驱动
export DB_DSN="user:pass@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True"
```

#### 4. 构建和运行

```bash
# 安装开发工具 (wire, mockgen, swag)
make init

# 生成 Wire 依赖注入代码
make wire

# 构建服务端二进制文件
make build

# 运行服务
./bin/server
```

#### 5. 访问

- HTTP API: `http://localhost:8000`
- Swagger UI: `http://localhost:8000/swagger/index.html`

### Docker 部署

#### 1. 构建镜像

```bash
# 交叉编译 linux/amd64 并构建 Docker 镜像
make image
```

#### 2. 运行容器

```bash
# 方式一：使用 Docker Compose（推荐）
cd deploy/docker-compose
docker-compose up -d

# 方式二：手动运行
docker run -d -p 8000:8000 -p 20325:20325 --name joylive-control-plane joylive-control-plane:latest
```

#### 3. Kubernetes 部署

```bash
kubectl apply -f deploy/deployment.yaml
```

## 构建命令

```bash
# 安装开发工具
make init

# 构建服务端二进制文件
make build

# 生成 Wire DI 代码
make wire

# 生成 Swagger 文档
make swagger

# 生成 Mock
make mock

# 运行测试
make test

# 构建 Docker 镜像
make docker

# 交叉编译并构建 Docker 镜像
make image

# 推送 Docker 镜像
make push
```

## 配置说明

### 配置文件

- `config/local.yml` - 开发环境
- `config/prod.yml` - 生产环境

### 主要配置项

| 配置项 | 说明 |
|---|---|
| `server.http` | HTTP 服务地址和端口 |
| `server.grpc` | gRPC 服务地址和端口 |
| `database` | 数据库驱动和连接串 |
| `redis` | Redis 连接配置 |
| `jwt` | JWT 签名密钥 |
| `log` | 日志级别、格式和输出 |
| `agent` | Agent 下载地址和自动推送配置 |

## 架构

```
┌─────────────────────────────────────────────────────┐
│                   joylive-agent                      │
│              (通过 HTTP 拉取策略)                     │
└───────────────────────┬─────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────┐
│              joylive-control-plane                   │
│  ┌──────────────────────────────────────────────┐   │
│  │  HTTP Server (Gin)     gRPC Server           │   │
│  │       │                      │               │   │
│  │  Middleware (CORS/JWT/日志/签名)               │   │
│  │       │                                      │   │
│  │  Handlers (21 个模块)                         │   │
│  │       │                                      │   │
│  │  Services (业务逻辑)                          │   │
│  │       │                                      │   │
│  │  Repositories (GORM)                         │   │
│  └──────────────────────────────────────────────┘   │
│       │                │                │            │
│    MySQL            Redis           注册中心          │
│  (策略存储)         (缓存)      (Nacos/K8s/Istio)    │
└─────────────────────────────────────────────────────┘
```

## 相关项目

1. [joylive-agent](https://github.com/jd-opensource/joylive-agent) - 基于字节码增强的 Java 微服务治理数据面 Agent。

2. [joylive-dashboard](https://github.com/jd-opensource/joylive-dashboard) - 微服务治理控制台，用于策略管理和监控。

3. [joylive-injector](https://github.com/jd-opensource/joylive-injector) - 云原生环境下自动注入 `joylive-agent` 的组件。

## 许可证

本项目基于 Apache License 开源。详见 [LICENSE](LICENSE) 文件。
