# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

JoyLive Control Plane is a microservice governance control plane for [joylive-agent](https://github.com/jd-opensource/joylive-agent). It provides centralized management of traffic routing, rate limiting, circuit breaking, fault injection, load balancing, and lane-based traffic isolation policies.

Module path: `github.com/jd-opensource/joylive-control-plane`

## Build and Development Commands

```bash
# Install dev tools (wire, mockgen, swag)
make init

# Build server binary
make build

# Generate Wire dependency injection code (required after changing wire.go or provider sets)
make wire

# Generate Swagger docs (runs wire first)
make swagger

# Run tests with coverage
make test

# Build Docker image for linux/amd64
make image

# Push Docker image to registry
make push

# Start docker-compose (MySQL + Redis), run migration, start server
make bootstrap
```

## Architecture

Clean architecture with dependency injection via Google Wire:

```
cmd/server/main.go → wire.DI → app.App
                                   │
        ┌──────────┬──────────┬────┴────┐
    HTTP Server  gRPC Server  Job     Task
        │
  middleware → handler → service → repository → DB (GORM)
```

### Key Layers

- **cmd/server/**: Entry point (`main.go`) and Wire dependency injection setup (`wire/wire.go`)
- **internal/handler/**: HTTP request handlers (6 files: base handler, all, service, space, application, agent)
- **internal/service/**: Business logic layer (16 files). Uses LRU cache + singleflight for request deduplication
- **internal/repository/**: Data access layer using GORM (15 files). Base `Repository` provides `DB(ctx)` and `Transaction(ctx, fn)`
- **internal/model/**: Domain models and DTOs (16 files). Includes tag conditions, lane rules, and `PolicyPath` interface for policy aggregation
- **internal/middleware/**: CORS, JWT authentication (strict/no-strict), request/response logging, API signature verification
- **internal/server/**: HTTP server (Gin), gRPC server (placeholder, no services registered), background Job, cron Task (gocron)
- **api/v1/**: Shared API response types (`Response`, `HandleSuccess`/`HandleError`) and error constants
- **pkg/**: Shared utilities (app lifecycle, config, crypto, encoding, JWT, logging, server interfaces, snowflake ID, GORM logger adapter)

### Adding a New Feature

1. Define model in `internal/model/`
2. Create repository in `internal/repository/` (embed `Repository` base struct)
3. Implement service in `internal/service/` (embed `Service` base struct, use LRU + singleflight pattern for caching)
4. Add handler in `internal/handler/` (embed `Handler` base struct)
5. Register handler in Wire provider set (`cmd/server/wire/wire.go`)
6. Add routes in `internal/server/http.go`
7. Run `make wire` to regenerate DI code

## Configuration

- Config files: `config/local.yml` (dev), `config/prod.yml` (prod)
- Environment variable `APP_CONF` overrides config file path
- Environment variables `DB_TYPE` and `DB_DSN` override database configuration
- Default ports: HTTP `8000`, gRPC `20325`
- Config structure: `env`, `sync.type`, `cache.size`/`cache.timeout`, `http.*`, `grpc.*`, `security.*`, `data.db`, `log.*`, `policy.*`, `agent.defaultUrl`

## Testing

Unit tests currently exist only in `pkg/` (crypto, encoding). The `test/server/` and `test/mocks/` directories referenced in the Makefile do not yet exist.

```bash
# Run all tests
make test

# Run specific package tests
go test ./pkg/crypto/... -v
```

## Key Patterns

- **Policy Aggregation**: `AllHandler.GetAll` aggregates all governance policies (load balance, route, limit, circuit break, permission, fault, auth, invocation) into a single response via `model.BuildService`/`BuildOrFillService`
- **Version-based Caching**: Clients pass a version number; returns 304 Not Modified if unchanged
- **LRU + Singleflight**: Services use `hashicorp/golang-lru/v2/expirable` for in-memory caching and `golang.org/x/sync/singleflight` for request deduplication
- **Multi-database Support**: MySQL, PostgreSQL, SQLite, OpenGauss via GORM drivers
- **Repository Base**: All repositories embed `Repository` which provides `DB(ctx)` (transaction-aware) and `Transaction(ctx, fn)`

## API Endpoints

All endpoints are under `/v1` prefix (no auth required currently):

- `GET /v1/space/:space/service/:service/version/:version` - Get all governance policies for a service
- `GET /v1/namespaces` - Get space codes
- `GET /v1/spaces` - List spaces
- `GET /v1/ns/:namespaceId/service/:service/version/:version` - Get service governance
- `GET /v1/ns/:namespaceId/services` - List services in namespace
- `GET /v1/application/:application` - Get application by name
- `GET /v1/ns/:namespaceId/application/:application` - Get application in namespace
- `GET /v1/ns/:namespaceId/application/:application/environments` - Get application environments
- `GET /v1/agentUrl` - Get agent download URL
- Swagger UI at `/swagger/*any`

## Dependencies

- Go 1.25
- Gin (HTTP framework)
- GORM + drivers (MySQL, PostgreSQL, SQLite, OpenGauss)
- Google Wire (DI)
- Viper (config)
- Zap (logging)
- gRPC
- hashicorp/golang-lru/v2 (LRU cache)
- golang.org/x/sync (singleflight)
- gocron (cron scheduler)
- golang-jwt/jwt/v5 (JWT)
- redis/go-redis/v9 (Redis client, currently unused)
- swag + gin-swagger (Swagger docs)
