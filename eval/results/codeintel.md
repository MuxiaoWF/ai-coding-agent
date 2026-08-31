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
    "edge_kinds": {
      "calls": 2,
      "defines": 2,
      "imports": 1,
      "uses": 1
    },
    "edges": 6,
    "relation_types": [
      "calls",
      "imports",
      "defines",
      "uses"
    ],
    "symbol_kinds": {
      "function": 3,
      "import": 2,
      "method": 2,
      "type": 1
    },
    "symbols": 8
  },
  "module": "codeintel",
  "python": {
    "edges": 1,
    "symbols": 5
  }
}
```
