#!/usr/bin/env bash

set -u
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
RESULTS="$ROOT/eval/results"
mkdir -p "$RESULTS"

run_eval() {
  local module="$1" cmd="$2" out="$3"
  echo ""
  echo "==> $module / $cmd"
  ( cd "$ROOT/services/$module" && go run "./cmd/$cmd" ) 2>&1 | tee "$RESULTS/$out"
}

run_eval codeintel  evalgraph     codeintel.md
run_eval validation evalpipeline validation.md
run_eval agent      evalreact     agent.md

# 汇总为一份报告
: > "$ROOT/eval/REPORT.md"
for f in codeintel.md validation.md agent.md; do
  [ -f "$RESULTS/$f" ] && cat "$RESULTS/$f" >> "$ROOT/eval/REPORT.md"
done
echo ""
echo "报告已生成：eval/REPORT.md"
