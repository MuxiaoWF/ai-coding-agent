# AI Coding Agent

一个基于微服务架构的 AI 编程助手，支持代码理解、智能补全、代码审查和自动验证。

## 架构

```
┌─────────────┐     WebSocket      ┌─────────────┐     gRPC      ┌─────────────┐
│   Frontend   │ ◄──────────────► │   Gateway    │ ◄───────────► │    Agent     │
│  (Next.js)   │                   │    :8080     │               │    :8081     │
└─────────────┘                    └─────────────┘               └──────┬──────┘
                                              │                         │
                                              │ gRPC                    │ gRPC
                                              ▼                         ▼
                                       ┌─────────────┐          ┌─────────────┐
                                       │  Validation  │          │   Tools     │
                                       │    :8084     │          │    :8083    │
                                       └─────────────┘          └─────────────┘
                                              │
                                              │ gRPC
                                              ▼
                                       ┌─────────────┐
                                       │  Code Intel  │
                                       │    :8082     │
                                       └─────────────┘
```

| 服务 | 端口 | 职责 |
|------|------|------|
| **Gateway** | :8080 | HTTP/WebSocket 入口，请求路由，会话管理 |
| **Agent** | :8081 | ReAct 循环，LLM 调用，工具编排 |
| **Code Intel** | :8082 | AST 解析，符号图，BM25 搜索，语义搜索 |
| **Tools** | :8083 | 文件读写，代码搜索，补丁应用，命令执行 |
| **Validation** | :8084 | 测试运行，Lint，类型检查，安全扫描，代码审查 |

## 技术栈

**后端:** Go 1.26 · gRPC · Protobuf · Eino (CloudWeGo LLM 框架) · pgx/v5 · PostgreSQL + pgvector

**前端:** Next.js 16 · React 19 · Zustand · Monaco Editor · xterm.js · Tailwind CSS 4

**基础设施:** PostgreSQL 16 (pgvector) · Docker Compose

## 快速开始

### 前置条件

- Go 1.26+
- Node.js 20+
- Docker (用于 PostgreSQL)
- protoc (Protocol Buffers 编译器)

### 1. 启动数据库

```bash
make infra
```

这会启动 PostgreSQL (pgvector)，自动执行 `migrations/` 下的 SQL 文件。

### 2. 生成 Proto 代码

```bash
make proto
```

### 3. 构建所有服务

```bash
make build
```

### 4. 启动后端服务

```bash
make run
```

按顺序启动: Tools → Code Intel → Validation → Agent → Gateway

### 5. 启动前端

```bash
make frontend-dev
```

访问 `http://localhost:3000`

### 环境变量

所有服务启动时会自动从项目根目录的 `.env` 文件读取环境变量。复制示例文件并填入你的配置:

```bash
cp .env.example .env
# 编辑 .env，填入 LLM_API_KEY 等
```

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `DATABASE_URL` | `postgres://agent:agent123@localhost:5432/ai_coding_agent` | PostgreSQL 连接串 |
| `LLM_PROVIDER` | `openai` | LLM 提供商 (`openai`、`claude` 或 `bailian`) |
| `LLM_API_KEY` | - | LLM API Key |
| `LLM_MODEL` | - | 模型名称 (默认 gpt-4o / claude-sonnet-4 / qwen-plus) |
| `AGENT_SERVICE_ADDR` | `localhost:8081` | Agent 服务地址 |
| `CODEINTEL_SERVICE_ADDR` | `localhost:8082` | Code Intel 服务地址 |
| `TOOL_SERVICE_ADDR` | `localhost:8083` | Tools 服务地址 |
| `VALIDATION_SERVICE_ADDR` | `localhost:8084` | Validation 服务地址 |

## 项目结构

```
ai-coding-agent/
├── proto/                    # Protobuf 定义
│   ├── gateway.proto         # 共享消息类型
│   ├── agent.proto           # Agent 服务 (ProcessMessage, GetSteps)
│   ├── tools.proto           # 工具服务 (ReadFile, SearchFiles, PatchFile, RunCommand)
│   ├── codeintel.proto       # 代码智能 (IndexFile, FindSymbol, SearchCode, SemanticSearch)
│   └── validation.proto      # 验证服务 (Validate, RunTests, RunLinter, ...)
├── services/
│   ├── gateway/              # HTTP/WebSocket 网关
│   │   ├── cmd/server/       # 入口
│   │   └── internal/
│   │       ├── handler/      # HTTP + WebSocket 处理器
│   │       └── router/       # Chi 路由
│   ├── agent/                # AI Agent 核心
│   │   ├── cmd/server/       # 入口
│   │   └── internal/
│   │       ├── react/        # ReAct 循环 (JSON-prompt + 原生 Eino 工具调用)
│   │       ├── llm/          # Eino LLM 客户端
│   │       ├── tools/        # 工具注册表 + gRPC 客户端
│   │       ├── codeintel/    # Code Intel gRPC 客户端
│   │       └── db/           # PostgreSQL 数据访问
│   ├── tools/                # 工具执行服务
│   │   └── internal/
│   │       ├── filesystem/   # 文件读写
│   │       ├── search/       # 代码搜索
│   │       └── terminal/     # 命令执行
│   ├── codeintel/            # 代码智能服务
│   │   └── internal/
│   │       ├── ast/          # AST 解析
│   │       ├── symbols/      # 符号提取
│   │       ├── graph/        # 符号图
│   │       ├── bm25/         # BM25 搜索
│   │       └── embeddings/   # pgvector 语义搜索
│   └── validation/           # 验证服务
│       └── internal/
│           ├── tests/        # 测试运行器
│           ├── lint/         # Lint 运行器
│           ├── types/        # 类型检查器
│           ├── security/     # 安全扫描器
│           └── review/       # LLM 代码审查
├── frontend/                 # Next.js 前端
│   └── src/
│       ├── app/              # App Router 页面
│       ├── components/
│       │   ├── chat/         # 聊天面板
│       │   ├── editor/       # Monaco 代码编辑器
│       │   ├── panel/        # 底部面板 (验证结果 + Agent 时间线)
│       │   ├── sidebar/      # 文件树
│       │   ├── terminal/     # xterm.js 终端
│       │   └── diff/         # Diff 查看器
│       ├── stores/           # Zustand 状态管理
│       └── hooks/            # WebSocket 等 hooks
├── migrations/               # SQL 迁移
│   ├── 001_initial.sql       # 表结构
│   └── 002_embeddings.sql    # pgvector 向量表
├── docker/                   # Docker Compose
├── docs/                     # 设计文档和实现计划
└── Makefile                  # 构建命令
```

## 核心功能

### Agent ReAct 循环

支持两种模式:
- **原生 Eino 工具调用** — 使用 `model.WithTools()` 绑定工具，LLM 直接生成结构化工具调用
- **JSON-prompt 回退** — 当 Eino 不可用时，通过系统提示引导 LLM 输出 JSON 格式的工具调用

### 代码智能

- **AST 解析** — Go 和 Python 的语法树解析
- **符号图** — 函数、类型、变量的定义和引用关系
- **BM25 搜索** — 基于关键词的代码搜索
- **语义搜索** — 基于 pgvector 的嵌入向量相似度搜索

### 验证服务

Agent 完成任务后自动运行:
- **测试** — `go test` / `pytest`
- **Lint** — `golangci-lint` / `ruff`
- **类型检查** — `go vet` / `mypy`
- **安全扫描** — `gosec` / `bandit`
- **代码审查** — LLM 驱动的代码审查

### 前端 IDE 界面

- 三栏布局: 文件树 | 编辑器 + 终端 + 底部面板 | 聊天
- Monaco Editor 代码编辑
- xterm.js 终端
- 底部面板: 验证结果 + Agent 执行时间线
- Ctrl+J 切换底部面板

## Makefile 命令

| 命令 | 说明 |
|------|------|
| `make proto` | 生成 Protobuf Go 代码 |
| `make build` | 构建所有 5 个服务 |
| `make run` | 按顺序启动所有服务 |
| `make test` | 运行所有服务的测试 |
| `make infra` | 启动 PostgreSQL (Docker) |
| `make infra-down` | 停止 PostgreSQL |
| `make frontend-dev` | 启动前端开发服务器 |
| `make clean` | 清理构建产物 |

## 开发

### 运行测试

```bash
make test
```

### 添加新工具

1. 在 `proto/tools.proto` 定义 RPC
2. 在 `services/tools/internal/` 实现
3. 在 `services/agent/internal/tools/client.go` 注册到工具注册表

### 添加新的验证检查

1. 在 `proto/validation.proto` 添加 RPC
2. 在 `services/validation/internal/` 实现检查逻辑
3. 在 `services/validation/cmd/server/main.go` 注册

## License

MIT
