SHELL := /bin/bash
.DEFAULT_GOAL := help

.PHONY: help
help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

.PHONY: backend-run
backend-run: ## 启动 Go 服务（:8080）
	cd backend-go && go run ./cmd/server

.PHONY: backend-test
backend-test: ## 运行 Go 测试
	cd backend-go && go test ./...

.PHONY: backend-fmt
backend-fmt: ## 格式化并静态检查 Go 代码
	cd backend-go && gofmt -w . && go vet ./...

.PHONY: agent-run
agent-run: ## 启动 Python 服务（:8000）
	cd agent-py && uv run uvicorn app.main:app --reload --port 8000

.PHONY: web-install
web-install: ## 安装前端依赖
	cd web && pnpm install

.PHONY: web-dev
web-dev: ## 启动前端（:5173）
	cd web && pnpm dev

.PHONY: up
up: ## 启动 PostgreSQL 与 Redis
	docker compose -f deploy/docker-compose.yml --env-file .env up -d

.PHONY: down
down: ## 停止基础设施
	docker compose -f deploy/docker-compose.yml --env-file .env down

.PHONY: ps
ps: ## 查看容器状态
	docker compose -f deploy/docker-compose.yml ps

.PHONY: logs
logs: ## 查看基础设施日志
	docker compose -f deploy/docker-compose.yml logs -f --tail=100

.PHONY: check
check: backend-fmt backend-test ## 提交前检查
	cd web && pnpm build

.PHONY: backend-build
backend-build: ## 编译并注入版本信息
	cd backend-go && CGO_ENABLED=0 go build -trimpath \
		-ldflags "-s -w \
		-X github.com/rose-ja/ai-code-review/backend-go/internal/buildinfo.Version=v0.2.0 \
		-X github.com/rose-ja/ai-code-review/backend-go/internal/buildinfo.Commit=$(shell git rev-parse --short HEAD)" \
		-o bin/server ./cmd/server

.PHONY: backend-lint
backend-lint: ## 需要先安装 golangci-lint
	cd backend-go && golangci-lint run ./...