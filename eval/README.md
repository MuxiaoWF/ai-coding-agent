# 项目能力评测脚本（eval）

## 三个评测程序

| 程序                 | 所在模块       | 测什么（真实代码路径）                                          | 产出指标                               |
|--------------------|------------|------------------------------------------------------|------------------------------------|
| `cmd/evalgraph`    | codeintel  | `ast` + `symbols` + `graph` 真实抽取与建图                  | 符号数、4 类关系边数、单机吞吐（符号/秒）             |
| `cmd/evalpipeline` | validation | `types.Parse*` / `security.Parse*` 真实解析器 + 真实 linter | 解析器召回率（Layer A）、真实工具端到端检出（Layer B） |
| `cmd/evalreact`    | agent      | `react.ReActLoop` + `tools.Registry` 真实调度            | 工具调度正确性、异常输入安全降级率                  |

## 如何运行得到真实数字

**方式一：一条命令跑全部（推荐）**

- Windows（PowerShell，在仓库根目录）：
  ```powershell
  powershell -File eval/run.ps1
  ```
- Git Bash / Linux / macOS：
  ```bash
  bash eval/run.sh
  ```

运行后会在 `eval/results/` 生成三个 `.md`，并汇总成 **`eval/REPORT.md`**（可直接贴进简历/述职材料）。

**方式二：单独跑某个模块**（调试用）

```bash
cd services/codeintel  && go run ./cmd/evalgraph
cd services/validation && go run ./cmd/evalpipeline
cd services/agent     && go run ./cmd/evalreact
```

> 前提：本机已安装 Go 1.26+。无需任何 LLM API Key、无需联网、无需起服务。

## 各数字的含义与可信度

### A. 永远可复现
- **符号图**：示例文件提取出 N 个符号、M 条关系边（calls/imports/defines/uses 四类）。这是架构事实，看代码即成立。
- **解析器召回率**：构造含已知故障的 go vet / gosec / bandit / mypy 输出，喂给项目自己的 `Parse*` 函数，统计恢复条数。这是真实代码逻辑，不依赖规模。
- **ReAct 调度/降级**：用脚本化 fake LLM 驱动真实 `ReActLoop`，验证「合法 JSON → 正确路由到工具」「畸形 JSON/纯文本/空串 → 安全降级为 finish，零 panic」。这是真实引擎行为。

### B. 装了工具才有
`evalpipeline` 的 Layer B 会尝试调用本机真实二进制：
- `go vet` —— Go 自带，通常可用，会真实检出注入的故障。
- `golangci-lint` / `gosec` —— 若未安装则自动跳过并在报告里写明 `skipped: not installed`，**绝不假装成功**。

安装后可解锁真实端到端数字：
```bash
# macOS / Linux
brew install golangci-lint gosec
# 或用 go install
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/securego/gosec/v2/cmd/gosec@latest
```
重跑 `run.ps1` / `run.sh` 即可看到 Layer B 的真实检出数。
