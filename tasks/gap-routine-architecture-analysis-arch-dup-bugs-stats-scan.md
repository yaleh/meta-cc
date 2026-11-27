---
id: gap-routine-architecture-analysis-arch-dup-bugs-stats-scan
title: "architecture-analysis: Normalized-body scan: AnalyzeBugs (96 lines) and
  AnalyzeBugsStats (59 lines) share a 0.91-similarity error-to-success fix-pair
  scan loop (lines 49-77 vs 156-"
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
Normalized-body scan: AnalyzeBugs (96 lines) and AnalyzeBugsStats (59 lines) share a 0.91-similarity error-to-success fix-pair scan loop (lines 49-77 vs 156-183) differing only in example accumulation, so one pairing fix must land twice.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794158973523` · ts `2026-11-08T17:29:33.523Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`AnalyzeBugs`、`AnalyzeBugsStats`
- 涉及文件：
- `internal/analyzer/bugs/bugs_analysis.go:37`
- `internal/analyzer/bugs/bugs_analysis.go:133`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract the shared scan into one helper parameterized by an example collector (or project the full result for stats); AC: one scan implementation, go test ./internal/analyzer/bugs/... green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-08T17:29:33.523Z

## 验证记录
- 复核（2026-11-27）：finding 为真。改动前 `AnalyzeBugs` 与 `AnalyzeBugsStats` 各自内联一份 error→success fix-pair 扫描：同一 `for j := i+1; j <= i+3` 3 位前瞻、同一 `consumed` success 账本、同一 `errs.CalculateErrorSignature` 分组，唯一差异是 `AnalyzeBugs` 额外累积 `examples`。
- 处置：**已修掉**。抽出唯一实现 `scanBugFixPairs(toolCalls, collectExample)`（`internal/analyzer/bugs/bugs_analysis.go:57`）；`AnalyzeBugs` 传入带 `limit` 语义的 example collector，`AnalyzeBugsStats` 传 `nil` collector（stats 路径完全不复制错误文本）。两个对外函数只把共享累加器投影成各自的 result 形状。
- 行为等价：前瞻窗口、consumed 记账、按 `Recurrences` 降序排序、example limit 语义均未变；既有测试 `TestAnalyzeBugs_FixPair` / `_Recurrence` / `_SortedByRecurrence` / `TestAnalyzeBugsStats_OmitsExamples` / `TestAnalyzeBugs_UnfixedErrorsCounted`（full + stats 两组）全绿。
- 实跑：`gofmt -l internal/analyzer/bugs/`（无输出）、`go build ./...`、`go test ./internal/analyzer/bugs/... ./internal/analyzer/ ./internal/analysis/... ./cmd/...` → 全部 `ok`。
- 提交：`6b9af8b refactor(bugs): extract shared error→success fix-pair scan`（1 file changed, 57 insertions(+), 64 deletions(-)）。
- L_D code:doc line-delta: docLines=0 codeLines=121 ratio=0.000 verdict=PASS (6b9af8b)

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-dup-bugs-stats-scan`（routine `architecture-analysis`，runId `architecture-analysis-1794158973523`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/bugs/bugs_analysis.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-bugs-stats-scan.md`