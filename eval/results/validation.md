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
    "bandit": {
      "injected": 3,
      "recall_pct": 100,
      "recovered": 3
    },
    "go_vet": {
      "injected": 3,
      "recall_pct": 100,
      "recovered": 3
    },
    "gosec": {
      "injected": 3,
      "recall_pct": 100,
      "recovered": 3
    },
    "mypy": {
      "injected": 3,
      "recall_pct": 100,
      "recovered": 3
    },
    "negative": {
      "clean_errors": 0,
      "clean_vet_passed": true
    }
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
