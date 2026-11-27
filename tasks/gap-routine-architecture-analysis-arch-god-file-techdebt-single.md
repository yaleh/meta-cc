---
id: gap-routine-architecture-analysis-arch-god-file-techdebt-single
title: "architecture-analysis: tech_debt.go is the package's only source file —
  534 lines (379 non-comment), 20 funcs, 7 types — holding four independent
  concerns: a per-language marker le"
status: ready
labels:
  - gap
  - routine-filed
  - architecture-analysis
parent: null
children: []
extra: {}
---
## Finding
tech_debt.go is the package's only source file — 534 lines (379 non-comment), 20 funcs, 7 types — holding four independent concerns: a per-language marker lexer with quote skipping, result aggregation/merge, session+filesystem analysis, and stats projection.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794331812318` · ts `2026-11-10T17:30:12.318Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`langSyntax`、`markerScanner`、`countLine`、`skipQuotedSpan`、`appendMarkerLabels`、`buildTechDebtResult`、`MergeTechDebtResults`、`GetTechDebt`、`ScanSourceDir`、`TechDebtResultStats`、`getFilePath`
- 涉及文件：
- `internal/analyzer/techdebt/tech_debt.go:77`
- `internal/analyzer/techdebt/tech_debt.go:135`
- `internal/analyzer/techdebt/tech_debt.go:156`
- `internal/analyzer/techdebt/tech_debt.go:229`
- `internal/analyzer/techdebt/tech_debt.go:283`
- `internal/analyzer/techdebt/tech_debt.go:339`
- `internal/analyzer/techdebt/tech_debt.go:438`
- `internal/analyzer/techdebt/tech_debt.go:493`
- `internal/analyzer/techdebt/tech_debt.go:525`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split into marker_scan.go (langSyntax..appendMarkerLabels), result_merge.go (buildTechDebtResult, unionEstimatedFields, combineProvenance, MergeTechDebtResults), analyze.go (GetTechDebt, ScanSourceDir, getFilePath) and stats.go (TechDebtResultStats); AC: no file exceeds 250 non-comment lines and go test ./internal/analyzer/techdebt/... stays green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-10T17:30:12.318Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-god-file-techdebt-single`（routine `architecture-analysis`，runId `architecture-analysis-1794331812318`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
处置结论：**已修掉**（行为等价重构）。`internal/analyzer/techdebt/tech_debt.go` 原为 534 行 / 379 非注释行，现按四个独立关注点拆分为同包多文件：

```
analyze.go           total=157  non-comment=120
marker_scan.go       total=155  non-comment=105
result_merge.go      total=121  non-comment=90
stats.go             total=56   non-comment=42
tech_debt.go         total=73   non-comment=35
scan_source_test.go  total=174  non-comment=117
result_merge_test.go total=105  non-comment=76
stats_test.go        total=66   non-comment=53
tech_debt_test.go    total=136  non-comment=122
testutil_test.go     total=101  non-comment=88
```

非注释行计数口径：`grep -vE '^\s*$' | grep -vE '^\s*//' | wc -l`（去空行 + 去纯注释行）。拆分后包内最大文件为 122 非注释行，全部文件均 ≤ 250，满足 Requested action 的 AC。

复跑命令与结果（在本任务 worktree 内、go1.24.9）：

```
$ gofmt -l internal/analyzer/techdebt/     # 无输出
$ go vet ./internal/analyzer/techdebt/...  # 通过
$ go test ./internal/analyzer/techdebt/...
ok  	github.com/yaleh/meta-cc/internal/analyzer/techdebt	0.005s
```

行为不变：仅做文件级拆分，导出符号、函数体、注释与 JSON 形状均未改动；测试文件按同一关注点拆分（scan_source_test.go / result_merge_test.go / stats_test.go）以同样满足「任何文件不超过 250 非注释行」。

- 该轴仍暗,理由:本任务为 techdebt 包内的行为等价文件拆分，L_D/L_G 架构读数由 architecture-analysis 例程的 archguard 探针产出，本次派发 worker 未运行该探针，故无新的 L_D/L_G 数值可记。

## Touches
- `internal/analyzer/techdebt/tech_debt.go`
- `internal/analyzer/techdebt/marker_scan.go`
- `internal/analyzer/techdebt/analyze.go`
- `internal/analyzer/techdebt/result_merge.go`
- `internal/analyzer/techdebt/stats.go`
- `internal/analyzer/techdebt/tech_debt_test.go`
- `internal/analyzer/techdebt/scan_source_test.go`
- `internal/analyzer/techdebt/result_merge_test.go`
- `internal/analyzer/techdebt/stats_test.go`
- `internal/analyzer/techdebt/testutil_test.go`
- `tasks/gap-routine-architecture-analysis-arch-god-file-techdebt-single.md`
