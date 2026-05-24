# AI Coding Agent - 项目结构与构建说明

## 目录结构总览

```
ai-coding-agent/
├── Makefile                         # 跨平台构建脚本 (Windows/Linux/macOS)
├── .env.example                     # 环境变量模板
│
├── proto/                           # Protobuf 定义层
│   ├── gateway.proto                #   共享消息类型 (ChatMessage, AgentEvent)
│   ├── agent.proto                  #   Agent 服务定义 (ProcessMessage, GetSteps)
│   ├── tools.proto                  #   工具服务定义 (ReadFile, SearchFiles, PatchFile, RunCommand)
│   ├── codeintel.proto              #   代码智能服务 (IndexFile, FindSymbol, SearchCode, SemanticSearch)
│   ├── validation.proto             #   验证服务 (Validate, RunTests, RunLinter, ...)
│   └── *.pb.go / *_grpc.pb.go      #   protoc 自动生成的 Go 代码
│
├── services/                        # 后端微服务 (Go)
│   ├── gateway/                     #   网关服务 (:8080)
│   ├── agent/                       #   Agent 核心 (:8081)
│   ├── codeintel/                   #   代码智能 (:8082)
│   ├── tools/                       #   工具执行 (:8083)
│   └── validation/                  #   验证服务 (:8084)
│
├── frontend/                        # 前端 (Next.js)
│   └── src/
│       ├── app/                     #   App Router 页面
│       ├── components/              #   UI 组件
│       ├── stores/                  #   Zustand 状态管理
│       └── hooks/                   #   自定义 Hooks
│
├── migrations/                      # SQL 迁移脚本
│   ├── 001_initial.sql              #   表结构 (projects, sessions, messages, agent_steps)
│   └── 002_embeddings.sql           #   pgvector 向量表
│
├── docker/                          # Docker 配置
│   └── docker-compose.yml           #   PostgreSQL (pgvector) 容器
│
├── bin/                             # 编译产物 (go build 输出)
│   ├── gateway.exe
│   ├── agent.exe
│   ├── tools.exe
│   ├── codeintel.exe
│   └── validation.exe
│
└── docs/                            # 文档
    └── architecture.md              #   本文件
```

## 服务架构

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

### 通信方式

| 连接 | 协议 | 说明 |
|------|------|------|
| Frontend ↔ Gateway | WebSocket | 实时双向消息流 |
| Gateway → Agent | gRPC | 请求路由，会话管理 |
| Agent → Tools | gRPC | 文件操作，搜索，命令执行 |
| Agent → Code Intel | gRPC | AST 解析，符号查询，语义搜索 |
| Gateway → Validation | gRPC | 代码质量检查 |
| 所有服务 → PostgreSQL | TCP | 数据持久化 |

## 各服务职责与文件结构

### 1. Gateway (:8080)

**职责:** HTTP/WebSocket 入口，请求路由，会话管理，代理 gRPC 调用。

```
services/gateway/
├── cmd/server/main.go               # 入口：加载 .env，连接 gRPC 服务，启动 HTTP 服务器
└── internal/
    ├── handler/
    │   ├── session.go               #   会话 CRUD (创建项目、会话)
    │   ├── websocket.go             #   WebSocket 升级、消息转发到 Agent
    │   ├── validation.go            #   REST 代理：POST /api/sessions/{id}/validate → Validation gRPC
    │   └── steps.go                 #   REST 代理：GET /api/sessions/{id}/steps → Agent gRPC
    └── router/
        └── router.go                #   Chi 路由定义 (REST + WebSocket 路由)
```

**构建理由:** 作为系统的统一入口，前端只需与 Gateway 通信。Gateway 负责将 WebSocket 消息转换为 gRPC 调用，隔离了前端与后端服务的直接依赖。

### 2. Agent (:8081)

**职责:** AI Agent 核心，ReAct 循环，LLM 调用，工具编排，对话持久化。

```
services/agent/
├── cmd/server/main.go               # 入口：初始化 LLM、DB、工具注册表，启动 gRPC 服务器
└── internal/
    ├── llm/
    │   ├── eino.go                  #   LLM 工厂 (OpenAI / Claude / 百炼)，EinoClient
    │   ├── eino_tools.go            #   Eino 工具适配器 (tools.Tool → eino BaseTool)
    │   └── eino_test.go             #   消息转换、工厂验证测试
    ├── react/
    │   ├── native.go                #   原生工具调用 ReAct 循环 (model.WithTools)
    │   └── loop.go                  #   JSON-prompt 回退 ReAct 循环
    ├── tools/
    │   ├── registry.go              #   工具注册表 (工具名 → gRPC 调用映射)
    │   └── client.go                #   Tools 服务 gRPC 客户端
    ├── codeintel/
    │   └── client.go                #   Code Intel 服务 gRPC 客户端
    └── db/
        └── db.go                    #   PostgreSQL 数据访问 (projects, sessions, messages, steps)
```

**构建理由:** Agent 是系统的大脑。独立出来可以单独扩展 LLM 调用逻辑，不影响其他服务。ReAct 循环有两种模式（原生工具调用 / JSON 回退），适配不同 LLM 能力。

### 3. Code Intel (:8082)

**职责:** 代码理解，AST 解析，符号图，BM25 搜索，语义搜索。

```
services/codeintel/
├── cmd/server/main.go               # 入口：启动 gRPC 服务器，连接 PostgreSQL
└── internal/
    ├── ast/
    │   ├── parser.go                #   Go AST 解析 (go/ast, go/parser)
    │   └── python.go                #   Python AST 解析 (树状正则)
    ├── symbols/
    │   └── extractor.go             #   符号提取 (函数、类型、变量、导入)
    ├── graph/
    │   └── graph.go                 #   符号图 (定义/引用关系，调用图)
    ├── bm25/
    │   └── index.go                 #   BM25 关键词搜索索引
    └── embeddings/
        └── index.go                 #   pgvector 语义搜索 (存储/查询向量)
```

**构建理由:** 代码分析是 CPU 密集型操作，独立部署可水平扩展。AST 解析和符号图为 Agent 提供代码理解能力，BM25 + 语义搜索提供多维度代码检索。

### 4. Tools (:8083)

**职责:** 工具执行层，文件读写，代码搜索，补丁应用，终端命令执行。

```
services/tools/
├── cmd/server/main.go               # 入口：启动 gRPC 服务器
└── internal/
    ├── filesystem/
    │   ├── read.go                  #   文件读取 (ReadFile, ListDirectory)
    │   └── patch.go                 #   补丁应用 (PatchFile — 基于 diff-match-patch)
    ├── search/
    │   └── search.go                #   文件搜索 (SearchFiles — grep 模式匹配)
    └── terminal/
        └── terminal.go              #   命令执行 (RunCommand — os/exec，60s 超时)
```

**构建理由:** 工具执行需要严格的沙箱隔离。独立服务可以限制文件系统访问范围、控制命令执行超时，防止 Agent 操作影响宿主机。

### 5. Validation (:8084)

**职责:** 代码质量检查，测试运行，Lint，类型检查，安全扫描，LLM 代码审查。

```
services/validation/
├── cmd/server/main.go               # 入口：启动 gRPC 服务器
└── internal/
    ├── tests/
    │   └── runner.go                #   测试运行器 (go test / pytest)
    ├── lint/
    │   └── runner.go                #   Lint 运行器 (golangci-lint / ruff)
    ├── types/
    │   └── checker.go               #   类型检查 (go vet / mypy)
    ├── security/
    │   └── scanner.go               #   安全扫描 (gosec / bandit)
    └── review/
        └── reviewer.go              #   LLM 代码审查 (Eino LLM 驱动)
```

**构建理由:** 验证是 Agent 完成任务后的收尾步骤，与 Agent 解耦后可以异步执行、独立扩展。LLM 代码审查复用了 Agent 的 LLM 配置。

## 前端结构

```
frontend/src/
├── app/
│   ├── layout.tsx                   # 根布局 (字体、全局样式)
│   ├── page.tsx                     # 首页 (项目列表/创建)
│   └── project/[id]/
│       └── page.tsx                 # IDE 主页面 (三栏布局)
│
├── components/
│   ├── chat/
│   │   ├── ChatPanel.tsx            # 聊天面板 (消息列表 + 发送)
│   │   ├── ChatMessage.tsx          # 单条消息渲染 (Markdown)
│   │   └── ChatInput.tsx            # 输入框 (多行、Enter 发送)
│   ├── editor/
│   │   └── CodeEditor.tsx           # Monaco Editor 代码编辑器
│   ├── terminal/
│   │   └── Terminal.tsx             # xterm.js 终端
│   ├── sidebar/
│   │   └── FileTree.tsx             # 文件树 (递归目录结构)
│   ├── panel/
│   │   ├── BottomPanel.tsx          # 底部面板容器 (Tab 切换、拖拽调整)
│   │   ├── ValidationPanel.tsx      # 验证结果展示 (分类折叠)
│   │   └── TimelinePanel.tsx        # Agent 时间线 (思维链可视化)
│   └── diff/
│       └── DiffViewer.tsx           # Diff 查看器
│
├── stores/
│   └── session.ts                   # Zustand 全局状态 (会话、文件、验证、时间线)
│
└── hooks/
    └── useWebSocket.ts              # WebSocket Hook (连接管理、消息收发)
```

**构建理由:** Next.js 16 App Router + React 19 服务端组件。Zustand 做轻量状态管理，Monaco Editor 提供专业级代码编辑，xterm.js 提供终端体验。

## 构建流程

### 依赖顺序

```
migrations/ ──────────────────────────────────────────┐
                                                       ▼
proto/*.proto ──► protoc ──► proto/*.pb.go        PostgreSQL
                                                       ▲
services/tools ────────────────────────────────────────┤
services/codeintel ────────────────────────────────────┤
services/validation ───────────────────────────────────┤
services/agent ──► depends on tools, codeintel ────────┤
services/gateway ──► depends on agent, validation ─────┘
frontend/ ──► npm run dev (独立)
```

### 启动顺序

服务间通过 gRPC 通信，被依赖的服务必须先启动：

```
1. PostgreSQL (Docker)          ← 数据库，所有服务依赖
2. Tools (:8083)                ← Agent 依赖
3. Code Intel (:8082)           ← Agent 依赖
4. Validation (:8084)           ← Gateway 依赖
5. Agent (:8081)                ← Gateway 依赖
6. Gateway (:8080)              ← 唯一对外暴露的端口
7. Frontend (:3000)             ← 连接 Gateway 的 WebSocket
```

### 编译产物

所有 Go 服务编译为独立二进制文件，输出到 `bin/` 目录：

```
bin/
├── gateway.exe      # HTTP/WebSocket 网关
├── agent.exe        # AI Agent 核心
├── tools.exe        # 工具执行服务
├── codeintel.exe    # 代码智能服务
└── validation.exe   # 验证服务
```

## 数据库设计

### 表结构

```sql
-- 项目表
projects (id UUID PK, name TEXT, path TEXT UNIQUE, created_at, updated_at)

-- 会话表 (一个项目可有多个对话会话)
sessions (id UUID PK, project_id FK, created_at, status)

-- 消息表 (对话历史)
messages (id UUID PK, session_id FK, role, content, created_at)

-- Agent 步骤表 (ReAct 循环执行记录)
agent_steps (id UUID PK, session_id FK, step_number, thought, action, action_input JSONB, observation, created_at)

-- 向量嵌入表 (语义搜索)
embeddings (id UUID PK, file_path, chunk_index, chunk_text, embedding VECTOR(1536), created_at)
```

### 设计决策

- **UUID 主键**: 分布式友好，无需中心化 ID 生成器
- **级联删除**: 删除项目自动清理所有关联会话、消息、步骤
- **JSONB**: `action_input` 使用 JSONB 存储，支持结构化工具参数的灵活查询
- **pgvector**: 向量索引使用 IVFFlat，平衡查询速度与内存占用

## 环境变量

所有服务从项目根目录的 `.env` 文件读取配置（通过 `godotenv`）：

| 变量 | 默认值 | 使用者 | 说明 |
|------|--------|--------|------|
| `DATABASE_URL` | `postgres://agent:agent123@localhost:5432/ai_coding_agent` | Agent, Code Intel | PostgreSQL 连接串 |
| `LLM_PROVIDER` | `openai` | Agent | LLM 提供商 (openai / claude / bailian) |
| `LLM_API_KEY` | - | Agent, Validation | LLM API Key (必填) |
| `LLM_MODEL` | 按 provider 默认 | Agent | 模型名称 |
| `AGENT_SERVICE_ADDR` | `localhost:8081` | Gateway | Agent gRPC 地址 |
| `CODEINTEL_SERVICE_ADDR` | `localhost:8082` | Agent | Code Intel gRPC 地址 |
| `TOOL_SERVICE_ADDR` | `localhost:8083` | Agent | Tools gRPC 地址 |
| `VALIDATION_SERVICE_ADDR` | `localhost:8084` | Gateway | Validation gRPC 地址 |

## 运行说明

### 前置条件

1. **Go 1.26+** — `go version` 验证
2. **Node.js 20+** — `node -v` 验证
3. **Docker Desktop** — 运行状态，`docker info` 验证
4. **protoc** — Protocol Buffers 编译器（仅修改 `.proto` 文件时需要）
5. **make** — Linux/macOS 自带；Windows 安装 `scoop install make` 或 `choco install make`

### 快速启动

```bash
make infra          # 启动数据库
make build          # 构建所有服务
make run            # 启动后端 (Ctrl+C 停止 gateway，其余 make stop)
make frontend-dev   # 另开终端，启动前端
```

### 其他命令

| 命令 | 说明 |
|------|------|
| `make help` | 显示所有可用命令 |
| `make proto` | 生成 Protobuf Go 代码 |
| `make test` | 运行所有测试 |
| `make stop` | 停止所有后端服务 |
| `make infra-down` | 停止数据库 |
| `make clean` | 清理 bin/ |
