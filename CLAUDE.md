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

# Generate mocks for testing
make mock

# Run tests with coverage
make test

# Build Docker image for linux/amd64
make image

# Push Docker image to registry
make push
```

## Architecture

Clean architecture with dependency injection via Google Wire:

```
cmd/server/main.go → wire.DI → app.App
                                   │
        ┌──────────┬──────────┬────┴────┬──────────┐
    HTTP Server  gRPC Server  Job     Task    Watchers
        │
  middleware → handler → service → repository → DB (GORM)
```

### Key Layers

- **cmd/server/**: Entry point and Wire dependency injection setup
- **internal/handler/**: HTTP request handlers (21 modules)
- **internal/service/**: Business logic layer
- **internal/repository/**: Data access layer using GORM
- **internal/model/**: Domain models and DTOs
- **internal/middleware/**: CORS, JWT authentication, logging, signature verification
- **internal/server/**: HTTP/gRPC server setup, background jobs, cron tasks
- **pkg/**: Shared utilities (config, crypto, jwt, logging, etc.)

### Adding a New Feature

1. Define model in `internal/model/`
2. Create repository in `internal/repository/` (embed `Repository` base struct)
3. Implement service in `internal/service/`
4. Add handler in `internal/handler/`
5. Register handler in Wire provider set (`cmd/server/wire/wire.go`)
6. Add routes in `internal/server/http.go`
7. Run `make wire` to regenerate DI code

## Configuration

- Config files: `config/local.yml` (dev), `config/prod.yml` (prod)
- Environment variable `APP_CONF` overrides config file path
- Environment variables `DB_TYPE` and `DB_DSN` override database configuration
- Default ports: HTTP `8000`, gRPC `20325`

## Testing

Tests are in `test/server/` with mocks in `test/mocks/`. Uses `go-sqlmock` for database mocking and `golang/mock` for interface mocking.

```bash
# Run all tests
make test

# Run specific test
go test ./test/server/handler/... -run TestFunctionName
```

## Key Patterns

- **Policy Aggregation**: `AllHandler.GetAll` aggregates all governance policies (load balance, route, limit, circuit break, permission, fault, auth, invocation) into a single response
- **Version-based Caching**: Clients pass a version number; returns 304 Not Modified if unchanged
- **Multi-database Support**: MySQL, PostgreSQL, SQLite, OpenGauss via GORM drivers
- **Repository Base**: All repositories embed `Repository` which provides `DB(ctx)` and `Transaction(ctx, fn)`

## API Endpoints

All endpoints are under `/v1` prefix. Key endpoints:
- `GET /v1/space/:space/service/:service/version/:version` - Get all governance policies for a service
- `POST /v1/login` - User authentication
- Swagger UI at `/swagger/index.html`

## Dependencies

- Go 1.25
- Gin (HTTP framework)
- GORM (ORM)
- Google Wire (DI)
- Viper (config)
- Zap (logging)
- gRPC
