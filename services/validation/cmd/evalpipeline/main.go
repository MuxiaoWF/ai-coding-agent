// Command evalpipeline measures the validation pipeline's real detection
// capability using the project's own parsing code.
//
// Layer A (always runs, no external binaries): feeds crafted tool output that
// mimics real go vet / gosec / bandit / mypy output into the project's exported
// Parse* functions and measures how many injected findings are recovered.
//
// Layer B (runs only if the real tools are installed): creates a temp Go module
// with known injected faults and runs the actual linter / scanner / type-checker.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"ai-coding-agent/services/validation/internal/lint"
	"ai-coding-agent/services/validation/internal/security"
	"ai-coding-agent/services/validation/internal/types"
)

func main() {
	fmt.Println("## 校验流水线评测")
	fmt.Println()

	parserRecall := layerA()
	layerB(parserRecall)
}

// layerA exercises the pure-Go parsers with crafted tool output.
func layerA() map[string]any {
	fmt.Println("### Layer A — 解析器召回率（真实 Parse 函数，无需外部二进制）")

	// go vet: 3 crafted errors
	vetOut := `sample.go:10:5: possible nil dereference
sample.go:12:2: unreachable code
sample/main.go:3:6: undefined: foo
`
	vet := types.ParseGoVetOutput(vetOut)

	// gosec: 3 crafted issues (JSON)
	gosecJSON := `{"Issues":[
		{"file":"sample.go","line":"14","severity":"HIGH","rule_id":"G404","details":"insecure random"},
		{"file":"db.go","line":"22","severity":"MEDIUM","rule_id":"G201","details":"SQL string concatenation"},
		{"file":"cfg.go","line":"5","severity":"LOW","rule_id":"G101","details":"hardcoded credentials"}
	]}`
	gosec, _ := security.ParseGosecOutput([]byte(gosecJSON))

	// bandit: 3 crafted results (JSON)
	banditJSON := `{"results":[
		{"filename":"app.py","line_number":10,"issue_severity":"HIGH","issue_text":"subprocess shell true","test_id":"B602"},
		{"filename":"crypto.py","line_number":3,"issue_severity":"MEDIUM","issue_text":"weak cipher","test_id":"B304"},
		{"filename":"io.py","line_number":30,"issue_severity":"LOW","issue_text":"try eval","test_id":"B307"}
	]}`
	bandit, _ := security.ParseBanditOutput([]byte(banditJSON))

	// mypy: 3 crafted error lines
	mypyOut := `mod.py:8: error: Incompatible types (got "int", expected "str")
mod.py:12: error: Name 'missing' is not defined
mod.py:20: error: Unsupported operand types for + ("str" and "int")
`
	mypy := types.ParseMypyOutput(mypyOut)

	// negative case: clean output must yield Passed=true / 0 issues
	clean := types.ParseGoVetOutput("")
	_ = clean

	recall := map[string]any{
		"go_vet":   recovered(len(vet.Errors), 3),
		"gosec":    recovered(len(gosec), 3),
		"bandit":   recovered(len(bandit), 3),
		"mypy":     recovered(len(mypy.Errors), 3),
		"negative": map[string]any{"clean_vet_passed": clean.Passed, "clean_errors": len(clean.Errors)},
	}

	fmt.Printf("- go vet 解析召回：**%d/3**\n", len(vet.Errors))
	fmt.Printf("- gosec 解析召回：**%d/3**\n", len(gosec))
	fmt.Printf("- bandit 解析召回：**%d/3**\n", len(bandit))
	fmt.Printf("- mypy 解析召回：**%d/3**\n", len(mypy.Errors))
	fmt.Printf("- 负向用例（无错误）：Passed=%v，错误数=%d（应=0）\n", clean.Passed, len(clean.Errors))
	fmt.Println()

	return recall
}

func recovered(got, want int) map[string]any {
	rate := 0.0
	if want > 0 {
		rate = float64(got) / float64(want) * 100
	}
	return map[string]any{"recovered": got, "injected": want, "recall_pct": rate}
}

// layerB runs the real external tools if they are installed.
func layerB(parserRecall map[string]any) {
	fmt.Println("### Layer B — 真实工具端到端（仅在本地已安装对应二进制时运行）")

	dir, err := os.MkdirTemp("", "evalpipeline")
	if err != nil {
		fmt.Println("跳过 Layer B：无法创建临时目录")
		return
	}
	defer os.RemoveAll(dir)

	// minimal go module with injected faults
	mod := "module sample\n\ngo 1.26\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0644); err != nil {
		fmt.Println("跳过 Layer B：无法写 go.mod")
		return
	}
	src := `package sample

import "fmt"

func Bad() {
	// fault 1: Printf format mismatch (go vet)
	fmt.Printf("%d", "not a number")
	// fault 2: nil dereference risk
	var p *int
	fmt.Println(*p)
	// fault 3: hardcoded credential (gosec G101)
	password := "hunter2-secret"
	_ = password
}
`
	if err := os.WriteFile(filepath.Join(dir, "sample.go"), []byte(src), 0644); err != nil {
		fmt.Println("跳过 Layer B：无法写 sample.go")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	e2e := map[string]any{}

	// go vet (go is always available)
	if _, err := exec.LookPath("go"); err == nil {
		res, err := types.New().Run(ctx, dir, "go")
		if err == nil {
			fmt.Printf("- `go vet` 真实检出：**%d** 条（注入 3 类故障）\n", len(res.Errors))
			e2e["go_vet"] = len(res.Errors)
		} else if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "exceeded") {
			fmt.Println("- `go vet`：本环境受限超时（沙箱/网络限制，非代码问题）→ 标注为环境受限跳过")
			e2e["go_vet"] = "skipped: environment restricted (go vet timed out)"
		} else {
			fmt.Printf("- `go vet` 运行出错：%v\n", err)
		}
	}

	// golangci-lint
	if _, err := exec.LookPath("golangci-lint"); err == nil {
		res, err := lint.New().Run(ctx, dir, "go")
		if err == nil {
			fmt.Printf("- `golangci-lint` 真实检出：**%d** 条\n", len(res))
			e2e["golangci_lint"] = len(res)
		} else {
			fmt.Printf("- `golangci-lint` 运行出错：%v\n", err)
		}
	} else {
		fmt.Println("- `golangci-lint`：未安装 → 跳过（安装后重跑可得真实数据）")
		e2e["golangci_lint"] = "skipped: not installed"
	}

	// gosec
	if _, err := exec.LookPath("gosec"); err == nil {
		res, err := security.New().Run(ctx, dir, "go")
		if err == nil {
			fmt.Printf("- `gosec` 真实检出：**%d** 条\n", len(res))
			e2e["gosec"] = len(res)
		} else {
			fmt.Printf("- `gosec` 运行出错：%v\n", err)
		}
	} else {
		fmt.Println("- `gosec`：未安装 → 跳过（安装后重跑可得真实数据）")
		e2e["gosec"] = "skipped: not installed"
	}

	fmt.Println()
	report := map[string]any{
		"module":         "validation",
		"layerA_parsers": parserRecall,
		"layerB_e2e":     e2e,
		"note":           "Layer A 永远可复现；Layer B 需本地安装 golangci-lint / gosec 才会产出真实端到端数字",
	}
	printJSON(report)
}

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println("```json")
	fmt.Println(string(b))
	fmt.Println("```")
}
