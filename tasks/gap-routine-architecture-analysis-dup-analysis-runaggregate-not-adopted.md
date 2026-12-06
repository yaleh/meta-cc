---
id: gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted
title: "architecture-analysis: AnalyzeErrors and AnalyzeBugs are 0.871
  normalized-token-similar and each re-inline the
  load→applyTimeWindow→stats_only→analyzer→warnings→marshalResult pipel"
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
AnalyzeErrors and AnalyzeBugs are 0.871 normalized-token-similar and each re-inline the load→applyTimeWindow→stats_only→analyzer→warnings→marshalResult pipeline that runAggregate (extracted 2026-10-30 in 58c9fb1) already encapsulates; the load prologue now appears 5× and error labels already drift ("failed to analyze errors" vs "analyze bugs failed" vs runAggregate's "%s failed"), so that fix's duplicate_pipeline_blocks_after=0 claim is false.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796516777913` · ts `2026-12-06T00:26:17.913Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`AnalyzeErrors`、`AnalyzeBugs`、`runAggregate`、`GetTechDebt`、`GetTimeline`
- 涉及文件：
- `internal/analysis/aggregates.go:15`
- `internal/analysis/aggregates.go:45`
- `internal/analysis/bugs.go:91`
- `internal/analysis/techdebt.go:19`
- `internal/analysis/timeline.go:22`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Extract loadWindowed(args) (returns entries, toolCalls, warnings, err) and delegate all five call sites to it; AC: exactly one s.loader.Load(args) and one applyTimeWindow call remain in internal/analysis, stats_only/full paths still return identical warnings and wrapped errors, and go test ./internal/analysis/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-06T00:26:17.913Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-analysis-runaggregate-not-adopted`（routine `architecture-analysis`，runId `architecture-analysis-1796516777913`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 处置
复核 + 修掉（不是「已注意到」）：`.quay/routine-findings.jsonl:198` 确有该 finding（findingId `dup-analysis-runaggregate-not-adopted`，routine `architecture-analysis`，runId `architecture-analysis-1796516777913`，symbols `AnalyzeErrors`/`AnalyzeBugs`/`runAggregate`/`GetTechDebt`/`GetTimeline`，verdict `duplicate-with-drift`），且 develop 上 AnalyzeErrors / AnalyzeBugs / runAggregate / GetTechDebt / GetTimeline 各自重复内联 load→applyTimeWindow 序言，QueryEditSequences / QueryToolSequences 再各自内联裸 load。

- 修法：`timeline.go` 提取 `loadSessionData(args)`（唯一 `s.loader.Load(args)` 调用点 + 唯一的 "failed to load session data" 包装）与 `loadWindowed(args)`（loadSessionData + 唯一 `applyTimeWindow` 调用）；5 个带时间窗的调用点（AnalyzeErrors、runAggregate、AnalyzeBugs、GetTechDebt、GetTimeline）改为 `loadWindowed`，两个序列工具改为 `loadSessionData`（不引入时间窗，行为不变）。
- 单一序言实核：`grep -rn 's.loader.Load(args)' internal/analysis/` → 仅 `timeline.go:67`（loadSessionData 内）；`grep -rn 'applyTimeWindow(' internal/analysis/*.go` → 定义 `timeline.go:100` + 唯一调用 `timeline.go:84`（loadWindowed 内）。
- 行为实核：warnings 透传与错误包装不变（load 错误统一为 `failed to load session data: %w`；analyzer 错误包装与 label 原样保留）；GetTimeline 仍丢弃 toolCalls；QueryEditSequences 的 "failed to locate project sessions" 空结果短路仍命中（包装文本包含该串）。
- 测试实核：`go test ./internal/analysis/...` → ok；`go vet ./internal/analysis/` 无输出；`gofmt -l internal/analysis/` 无输出。
- L_D duplication: load_call_sites_after=1 window_call_sites_after=1 windowed_delegations=5 raw_delegations=2 codeAdded=42 codeDeleted=35 window=develop...HEAD（源码 internal/analysis/{aggregates,bugs,sequences,techdebt,timeline}.go，不含任务记录文件）

## Touches
- `internal/analysis/aggregates.go`
- `internal/analysis/bugs.go`
- `internal/analysis/sequences.go`
- `internal/analysis/techdebt.go`
- `internal/analysis/timeline.go`
- `tasks/gap-routine-architecture-analysis-dup-analysis-runaggregate-not-adopted.md`
