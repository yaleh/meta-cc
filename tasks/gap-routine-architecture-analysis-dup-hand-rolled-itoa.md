---
id: gap-routine-architecture-analysis-dup-hand-rolled-itoa
title: "architecture-analysis: Three byte-identical 11-line hand-rolled
  integer-to-decimal loops; the production copy at quality_analysis.go:153
  reimplements stdlib strconv.Itoa and the tw"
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
Three byte-identical 11-line hand-rolled integer-to-decimal loops; the production copy at quality_analysis.go:153 reimplements stdlib strconv.Itoa and the two test copies duplicate it.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1795911847447` · ts `2026-11-29T00:24:07.447Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`itoa`
- 涉及文件：
- `internal/analyzer/provenance_helpers_test.go:69`
- `internal/analyzer/techdebt/testutil_test.go:22`
- `internal/analyzer/quality/quality_analysis.go:153`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Replace all three with strconv.Itoa and delete the helpers; AC: zero 'func itoa' definitions remain and go test ./internal/analyzer/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-29T00:24:07.447Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-hand-rolled-itoa`（routine `architecture-analysis`，runId `architecture-analysis-1795911847447`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
复核结论：finding 属实。三处均为逐字节相同的 11 行手写十进制格式化循环，语义与 `strconv.Itoa` 一致（仅处理 n≥0，调用点均为非负计数）。

处置（已修掉，非「已注意到」）：
- `internal/analyzer/quality/quality_analysis.go`：4 处 `RawValue` 构造改用 `strconv.Itoa`，删除 `func itoa`，补 `strconv` 导入。
- `internal/analyzer/provenance_helpers_test.go`：删除重复的 `func itoa` 测试副本。
- `internal/analyzer/techdebt/testutil_test.go`：删除重复的 `func itoa` 测试副本。
- 连带消费点（不删则编译失败，故随本次一并改为 `strconv.Itoa`）：`internal/analyzer/provenance_enforcement_test.go:459`（包内已导入 strconv）、`internal/analyzer/techdebt/stats_test.go:21`（补 `strconv` 导入）。

实跑核验（在任务 worktree 内）：
- `grep -rn "func itoa" internal/` → 无输出（zero definitions）。
- `grep -rn "itoa(" internal/` → 无输出（zero call sites）。
- `go build ./internal/analyzer/...` → exit 0。
- `go test ./internal/analyzer/quality/... ./internal/analyzer/techdebt/... ./internal/analyzer/` → 三个包均 ok，exit 0。
- `gofmt -l internal/` → 无未格式化文件。

说明（去重/结构轴）：本次改动本身即去重，未另跑外部去重探针产出数值。

该轴仍暗,理由:本次为去重实现改动，未运行去重轴探针产出数值读数

## Touches
- `internal/analyzer/provenance_helpers_test.go`
- `internal/analyzer/techdebt/testutil_test.go`
- `internal/analyzer/quality/quality_analysis.go`
- `internal/analyzer/provenance_enforcement_test.go`
- `internal/analyzer/techdebt/stats_test.go`
- `tasks/gap-routine-architecture-analysis-dup-hand-rolled-itoa.md`
