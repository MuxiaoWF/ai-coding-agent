$ErrorActionPreference = "Continue"
$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$results = Join-Path $root "eval/results"
New-Item -ItemType Directory -Force -Path $results | Out-Null

function Run-Eval($module, $cmd, $out) {
    Write-Host "`n==> $module / $cmd" -ForegroundColor Cyan
    Push-Location (Join-Path $root "services/$module")
    try {
        go run "./cmd/$cmd" 2>&1 | Tee-Object (Join-Path $results $out)
    } catch {
        Write-Host "运行失败: $_" -ForegroundColor Red
    } finally {
        Pop-Location
    }
}

Run-Eval "codeintel"  "evalgraph"     "codeintel.md"
Run-Eval "validation" "evalpipeline" "validation.md"
Run-Eval "agent"      "evalreact"     "agent.md"

# 汇总为一份报告
$report = Join-Path $root "eval/REPORT.md"
"" | Set-Content $report
foreach ($f in @("codeintel.md","validation.md","agent.md")) {
    $p = Join-Path $results $f
    if (Test-Path $p) { Get-Content $p | Add-Content $report }
}
Write-Host "`n报告已生成：eval/REPORT.md" -ForegroundColor Green
