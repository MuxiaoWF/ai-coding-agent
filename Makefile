.PHONY: proto build run test infra infra-down clean frontend-dev stop help

# Windows 下二进制需要 .exe 后缀
ifeq ($(OS),Windows_NT)
  EXT := .exe
else
  EXT :=
endif

SERVICES := tools codeintel validation agent gateway
BINS := $(foreach s,$(SERVICES),bin/$(s)$(EXT))

help: ## 显示帮助
	@echo ""
	@echo "  AI Coding Agent - 可用命令:"
	@echo ""
	@echo "    make proto          生成 Protobuf Go 代码"
	@echo "    make build          构建所有 5 个服务"
	@echo "    make run            构建并启动所有后端服务"
	@echo "    make stop           停止所有后端服务"
	@echo "    make test           运行所有测试"
	@echo "    make infra          启动 PostgreSQL (Docker)"
	@echo "    make infra-down     停止 PostgreSQL"
	@echo "    make frontend-dev   启动前端开发服务器"
	@echo "    make clean          清理构建产物"
	@echo ""

proto: ## 生成 Protobuf Go 代码
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/*.proto

build: $(BINS) ## 构建所有 5 个服务

bin/%$(EXT): | bin/
	@echo "构建 $*..."
	@cd services/$* && go build -o ../../$@ ./cmd/server

bin/:
	@mkdir -p bin

run: build ## 构建并启动所有后端服务 (Ctrl+C 停止 gateway，其余需 make stop)
	@echo "启动 Tools (:8083)..."
	@bin/tools$(EXT) &
	@sleep 1
	@echo "启动 Code Intel (:8082)..."
	@bin/codeintel$(EXT) &
	@sleep 1
	@echo "启动 Validation (:8084)..."
	@bin/validation$(EXT) &
	@sleep 1
	@echo "启动 Agent (:8081)..."
	@bin/agent$(EXT) &
	@sleep 1
	@echo ""
	@echo "  后端服务已启动:"
	@echo "    Gateway    : http://localhost:8080"
	@echo "    Agent      : localhost:8081"
	@echo "    Code Intel : localhost:8082"
	@echo "    Tools      : localhost:8083"
	@echo "    Validation : localhost:8084"
	@echo ""
	@echo "  停止所有服务: make stop"
	@echo ""
	@bin/gateway$(EXT)

stop: ## 停止所有后端服务
ifeq ($(OS),Windows_NT)
	@-taskkill /f /im gateway$(EXT) 2>nul
	@-taskkill /f /im agent$(EXT) 2>nul
	@-taskkill /f /im tools$(EXT) 2>nul
	@-taskkill /f /im codeintel$(EXT) 2>nul
	@-taskkill /f /im validation$(EXT) 2>nul
else
	@-pkill -f "bin/gateway" 2>/dev/null || true
	@-pkill -f "bin/agent" 2>/dev/null || true
	@-pkill -f "bin/tools" 2>/dev/null || true
	@-pkill -f "bin/codeintel" 2>/dev/null || true
	@-pkill -f "bin/validation" 2>/dev/null || true
endif
	@echo "所有服务已停止。"

test: ## 运行所有服务的测试
	cd services/gateway && go test ./...
	cd services/agent && go test ./...
	cd services/tools && go test ./...
	cd services/codeintel && go test ./...
	cd services/validation && go test ./...

infra: ## 启动 PostgreSQL (Docker)
	docker compose -f docker/docker-compose.yml up -d

infra-down: ## 停止 PostgreSQL
	docker compose -f docker/docker-compose.yml down

frontend-dev: ## 启动前端开发服务器
	cd frontend && npm run dev

clean: ## 清理构建产物
	rm -rf bin/
