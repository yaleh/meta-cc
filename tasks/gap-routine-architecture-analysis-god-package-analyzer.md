---
id: gap-routine-architecture-analysis-god-package-analyzer
title: "architecture-analysis: internal/analyzer is 2884 non-test LOC in 17
  files with 58 functions and 43 structs, tripping every god-package threshold
  (files>=10, funcs>=40, structs>=15)"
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
internal/analyzer is 2884 non-test LOC in 17 files with 58 functions and 43 structs, tripping every god-package threshold (files>=10, funcs>=40, structs>=15), and hosts at least eight unrelated analysis domains behind no internal package boundary.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793003869299` · ts `2026-10-26T08:37:49.299Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`GetTechDebt`、`ScanSourceDir`、`BuildEditSequences`、`AnalyzeBugs`、`AnalyzeErrors`、`QualityScan`、`GetTimeline`、`GetWorkPatterns`、`DetectFileChurn`、`DetectIdlePeriods`
- 涉及文件：
- `internal/analyzer/interfaces.go:6`
- `internal/analyzer/tech_debt.go:282`
- `internal/analyzer/edit_sequences.go:172`
- `internal/analyzer/bugs_analysis.go:35`
- `internal/analyzer/errors_analysis.go:42`
- `internal/analyzer/timeline.go:98`
- `internal/analyzer/work_patterns.go:36`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Extract domains one at a time into internal/analyzer/<domain> subpackages behind the existing interfaces.go contracts, starting with techdebt (533 lines); AC: each subpackage has its own go test target and internal/analyzer keeps only facade and interface code.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-26T08:37:49.299Z

## Disposition
- 复核：2026-10-26 在 `task/gap-routine-architecture-analysis-god-package-analyzer` 上逐字复核 `.quay/routine-findings.jsonl` 第 4 行的 finding（findingId `god-package-analyzer`、runId `architecture-analysis-1793003869299`、verdict `confirmed`）：`internal/analyzer` 顶层确有 17 个非测试 `.go` 文件、2884 非测试 LOC、58 个函数、43 个 struct，三项 god-package 阈值（files>=10 / funcs>=40 / structs>=15）全部越过，缺陷成立。
- 处置：已修复。按 finding 的分域方案把分析域提取为独立子包：`bugs`、`editseq`、`errs`、`quality`、`session`、`techdebt`、`timeline`、`workpatterns`；共享的 ADR-007 `DataSource` 类型下沉到 `internal/analyzer/provenance`。`internal/analyzer` 只保留六个域接口、`DefaultAnalyzer`、`DataSource` 再导出与兼容 facade（类型别名 + 转发函数），外部 `analyzer.*` 调用方无需改动。每个子包都有独立的 `go test ./internal/analyzer/<domain>/...` 目标。
- 可核读数（非测试文件/函数/struct）：`internal/analyzer` 顶层 4 / 29 / 1（`data_source.go`、`doc.go`、`facade.go`、`interfaces.go`），三项均在阈值以下；各子包 `bugs` 1/2/4、`editseq` 1/6/6、`errs` 2/4/6、`quality` 1/3/2、`session` 6/15/10、`techdebt` 1/13/4、`timeline` 1/5/4、`workpatterns` 1/2/2、`provenance` 1/0/0，无一越过阈值。
- 测试读数：`go test ./internal/analyzer/...` → 10 个包全部 `ok`（`provenance` 无测试文件）；`go test ./internal/analysis/... ./internal/query/... ./internal/mcp/...` → 全部 `ok`；`go build ./...` 通过。ADR-007 的 provenance 强制测试已改为递归发现 facade 与全部子包的 `*Result`/`*Stats`，不再依赖单一包目录。
- 说明：finding 建议逐域提取、从 techdebt 开始；本任务直接完成全部域的提取以达成其声明的终态 AC（`internal/analyzer` 只剩 facade 与接口代码），域内测试随实现一起迁移，行为语义不变。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-analyzer`（routine `architecture-analysis`，runId `architecture-analysis-1793003869299`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Dark axis
- L_D: codeLines=947 docLines=0 ratio=0.000（源码提交 71ecba7 相对 develop 的 numstat，不含任务记录文件）

## Touches
- `internal/analyzer/bugs/bugs_analysis.go`
- `internal/analyzer/bugs/bugs_analysis_test.go`
- `internal/analyzer/data_source.go`
- `internal/analyzer/doc.go`
- `internal/analyzer/editseq/edit_sequences.go`
- `internal/analyzer/editseq/edit_sequences_test.go`
- `internal/analyzer/editseq/testutil_test.go`
- `internal/analyzer/errs/errors.go`
- `internal/analyzer/errs/errors_analysis.go`
- `internal/analyzer/errs/errors_analysis_test.go`
- `internal/analyzer/errs/errors_test.go`
- `internal/analyzer/errs/testdata/error_corpus.json`
- `internal/analyzer/errs/testutil_test.go`
- `internal/analyzer/facade.go`
- `internal/analyzer/interfaces.go`
- `internal/analyzer/provenance/datasource.go`
- `internal/analyzer/provenance_enforcement_test.go`
- `internal/analyzer/provenance_helpers_test.go`
- `internal/analyzer/quality/quality_analysis.go`
- `internal/analyzer/quality/quality_analysis_test.go`
- `internal/analyzer/quality/testutil_test.go`
- `internal/analyzer/session/churn.go`
- `internal/analyzer/session/idle.go`
- `internal/analyzer/session/patterns.go`
- `internal/analyzer/session/patterns_test.go`
- `internal/analyzer/session/sequences.go`
- `internal/analyzer/session/stats.go`
- `internal/analyzer/session/stats_test.go`
- `internal/analyzer/session/workflow.go`
- `internal/analyzer/session/workflow_test.go`
- `internal/analyzer/techdebt/tech_debt.go`
- `internal/analyzer/techdebt/tech_debt_test.go`
- `internal/analyzer/techdebt/testutil_test.go`
- `internal/analyzer/timeline/timeline.go`
- `internal/analyzer/timeline/timeline_test.go`
- `internal/analyzer/workpatterns/work_patterns.go`
- `internal/analyzer/workpatterns/work_patterns_test.go`
- `tasks/gap-routine-architecture-analysis-god-package-analyzer.md`
