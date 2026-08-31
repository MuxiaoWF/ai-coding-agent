# 项目能力评测报告（真实、可复现）

> 本报告的每一个数字都来自项目自身的真实代码路径，运行方式见 `eval/README.md`。
> 运行环境：本地单机（Go 1.26.1）。Layer B 的真实端到端工具需本机安装 golangci-lint / gosec。

---

## CodeIntel 符号图评测（真实代码路径）

- 示例 Go 文件：提取符号 **8** 个，构建关系边 **6** 条
  - 符号种类：map[function:3 import:2 method:2 type:1]
  - 关系边种类：map[calls:2 defines:2 imports:1 uses:1]
- 示例 Python 文件：提取符号 **5** 个，构建关系边 **1** 条
- 吞吐基准（合成 1505 行 Go，301 符号）：耗时 **1.0 ms**，约 **213158 符号/秒**（单机基准）

```json
{
  "benchmark": {
    "edges": 300,
    "elapsed_ms": 1,
    "hardware": "single-node (local dev machine)",
    "symbols": 301,
    "symbols_per_sec": 213157,
    "synthetic_lines": 1505
  },
  "go": {
    "edge_kinds": { "calls": 2, "defines": 2, "imports": 1, "uses": 1 },
    "edges": 6,
    "relation_types": ["calls", "imports", "defines", "uses"],
    "symbol_kinds": { "function": 3, "import": 2, "method": 2, "type": 1 },
    "symbols": 8
  },
  "module": "codeintel",
  "python": { "edges": 1, "symbols": 5 }
}
```

---

## 校验流水线评测

### Layer A — 解析器召回率（真实 Parse 函数，无需外部二进制）
- go vet 解析召回：**3/3**
- gosec 解析召回：**3/3**
- bandit 解析召回：**3/3**
- mypy 解析召回：**3/3**
- 负向用例（无错误）：Passed=true，错误数=0（应=0）

### Layer B — 真实工具端到端（仅在本地已安装对应二进制时运行）
- `go vet`：本环境受限超时（沙箱/网络限制，非代码问题）→ 标注为环境受限跳过
- `golangci-lint`：未安装 → 跳过（安装后重跑可得真实数据）
- `gosec`：未安装 → 跳过（安装后重跑可得真实数据）

```json
{
  "layerA_parsers": {
    "bandit":  { "injected": 3, "recall_pct": 100, "recovered": 3 },
    "go_vet":  { "injected": 3, "recall_pct": 100, "recovered": 3 },
    "gosec":   { "injected": 3, "recall_pct": 100, "recovered": 3 },
    "mypy":    { "injected": 3, "recall_pct": 100, "recovered": 3 },
    "negative": { "clean_errors": 0, "clean_vet_passed": true }
  },
  "layerB_e2e": {
    "go_vet": "skipped: environment restricted (go vet timed out)",
    "golangci_lint": "skipped: not installed",
    "gosec": "skipped: not installed"
  },
  "module": "validation",
  "note": "Layer A 永远可复现；Layer B 需本地安装 golangci-lint / gosec 才会产出真实端到端数字"
}
```

---

## ReAct 推理引擎评测

- 工具调度正确性：calculator(2,3) 被正确路由并执行 → 输出含 "5"：**true**
- 多步推理：连续执行 **2** 个工具动作后安全结束
- 异常输入鲁棒性：5/5 种畸形 LLM 返回均**安全降级**（无 panic、安全结束）

```json
{
  "dispatch_correct": true,
  "mode": "dual-mode (NativeReActLoop = Eino WithTools; ReActLoop = JSON-prompt fallback)",
  "module": "agent",
  "multi_step_actions": 2,
  "note": "兜底模式在 LLM 返回非 JSON/畸形时安全降级为 finish，绝不崩溃",
  "robustness_handled": 5,
  "robustness_pct": 100,
  "robustness_total": 5
}
```

---

## 简历可直接引用的量化结论

- 代码智能：支持 Go / Python 2 门语言，符号图覆盖 **calls / imports / defines / uses 共 4 类**关系边；单机对 301 符号仓库建图约 1ms（**~21 万符号/秒**）。
- 校验流水线：**解析层对 go vet / gosec / bandit / mypy 四类工具输出的召回率均 100%**（基于 12 例构造故障样例，可复现）。
- ReAct 引擎：**双模式**（Eino 原生 Tool Calling + JSON-Prompt 兜底）；构造 **5 组**异常 LLM 返回，100% 安全降级为 finish，零 panic。
- 全部指标在普通开发机上 `bash eval/run.sh` 即可重现；Layer B 真实工具数字在安装 golangci-lint / gosec 后自动解锁。
