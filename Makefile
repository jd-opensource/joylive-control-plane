repo=hub.docker.com
project=joylive
imageProject=$(repo)/$(project)
version=1.0.0-$(shell git rev-parse --short HEAD)
#version:=1.0.0-$(shell git rev-parse --short HEAD)-$(shell date +%Y%m%d%H%M%S)

.PHONY: init
init:
	go install github.com/google/wire/cmd/wire@latest
	go install github.com/golang/mock/mockgen@latest
	go install github.com/swaggo/swag/cmd/swag@latest

.PHONY: bootstrap
bootstrap:
	cd ./deploy/docker-compose && docker compose up -d && cd ../../
	go run ./cmd/migration
	nunu run ./cmd/server

.PHONY: mock
mock:
	mockgen -source=internal/service/user.go -destination test/mocks/service/user.go
	mockgen -source=internal/repository/user.go -destination test/mocks/repository/user.go
	mockgen -source=internal/repository/repository.go -destination test/mocks/repository/repository.go

.PHONY: test
test:
	go test -coverpkg=./internal/handler,./internal/service,./internal/repository -coverprofile=./coverage.out ./test/server/...
	go tool cover -html=./coverage.out -o coverage.html

.PHONY: build
build:
	go build -ldflags="-s -w" -o ./bin/server ./cmd/server

.PHONY: docker
docker:
	docker build -f deploy/build/Dockerfile --build-arg APP_RELATIVE_PATH=./cmd/task -t 1.1.1.1:5000/demo-task:v1 .

.PHONY: swagger
swagger: wire
	swag init  -g cmd/server/main.go -o ./docs --parseDependency

wire:
	wire ./cmd/server/wire

image-all: image push

image:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -o ./bin/joylive-control-plane ./cmd/server
	DOCKER_SCAN_SUGGEST=false
	docker build --platform linux/amd64 -t $(imageProject)/joylive-control-plane-openeuler22-amd64:$(version) -f deploy/build/local.dockerfile .

push:
	docker push $(imageProject)/joylive-control-plane-openeuler22-amd64:$(version)