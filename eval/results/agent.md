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
