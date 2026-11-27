---
id: gap-routine-architecture-analysis-arch-dup-timestamp-format-policy
title: "architecture-analysis: Five fallback timestamp parsers encode two
  divergent format sets (3 formats including RFC3339Nano in analysis/timeline
  and analyzer/timeline; 2 formats witho"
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
Five fallback timestamp parsers encode two divergent format sets (3 formats including RFC3339Nano in analysis/timeline and analyzer/timeline; 2 formats without Nano in errs twice and query/stats), so the same timestamp parses or is dropped depending on which tool path reads it.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794158973523` · ts `2026-11-08T17:29:33.523Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`parseEntryTimestamp`、`entryToTimestamp`、`AnalyzeErrors`、`AnalyzeErrorsStats`
- 涉及文件：
- `internal/analysis/timeline.go:153`
- `internal/analyzer/timeline/timeline.go:67`
- `internal/analyzer/errs/errors_analysis.go:53`
- `internal/analyzer/errs/errors_analysis.go:172`
- `internal/query/stats/stats.go:250`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move one ParseTimestamp helper into a shared package (e.g. internal/types) and repoint all five sites; AC: one format list, a cross-analyzer timestamp-parity test passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-08T17:29:33.523Z

## 复核结论（处置）
- **重复属实**：五处解析面共享两份格式表 —— analysis/timeline `parseEntryTimestamp` 与 analyzer/timeline
  `entryToTimestamp` 用 3 项表（含 `time.RFC3339Nano`）；analyzer/errs 的 `entryTimeRange`（同时服务
  `AnalyzeErrors` 与 `AnalyzeErrorsStats`，即 finding 的 53/172 两行）与 query/stats `GenerateSessionStats`
  的内联解析用 2 项表。复核时 errs 的两份已在 commit `7075d9b` 中被合并成一份共享的 `entryTimeRange`，
  故实测剩余 4 个函数体、对应 finding 的 5 个调用面。
- **「同一时间戳有路径解析、有路径丢弃」这一行为分歧不成立（实测）**：Go 的 `time.Parse` 在秒字段后
  接受小数秒，即使 layout 里没写 `.999...`；且 `"2006-01-02T15:04:05.000Z"` 是 `time.RFC3339` 的严格子集。
  ⇒ 2 项表在行为上接受 3 项表的全部输入（探针实测 RFC3339 解析 `2026-01-01T00:30:00.123456789Z` 成功）。
  从共享表里删掉 `time.RFC3339Nano` 后 cross-analyzer parity 测试仍然全绿，反证修复前不存在可观测的
  parse/drop 分裂。真正的风险是**双表会漂移**：任何只加进一份表的新 layout 都会把工具路径悄悄劈开。
- **处置**：新增 `internal/types/timestamp.go`（唯一 `TimestampLayouts` + `ParseTimestamp`），把
  analysis/timeline、analyzer/timeline、analyzer/errs、query/stats 四个文件的解析全部改为调用它
  （errs 的一个函数覆盖两个调用面）；production `.go` 中位于 `internal/types/timestamp.go` 之外的
  会话时间戳 layout 声明数由 4 → 0。

## Evidence
- 实现提交：`2a9f36d` refactor(types): share one ParseTimestamp across the five session-timestamp parsers（任务分支 task/gap-routine-architecture-analysis-arch-dup-timestamp-format-policy）。
- 唯一格式表读数：`grep -rn '2006-01-02T15:04:05.000Z' --include=*.go internal cmd | grep -v _test.go | grep -v internal/types/timestamp.go` → 0 行；
  `grep -rn 'types.ParseTimestamp(' --include=*.go internal | grep -v _test.go` → 4 个调用点
  （analysis/timeline.go:135、analyzer/timeline/timeline.go:69、analyzer/errs/errors_analysis.go:49、query/stats/stats.go:254）。
- 实跑（2026-11-27，worktree）：`go test ./internal/types ./internal/analysis ./internal/analyzer/timeline ./internal/analyzer/errs ./internal/query/stats` → 全部 `ok`；`go test ./internal/...` 全绿；`gofmt -l internal/` 无输出；`go vet` 通过。
- cross-analyzer parity：`TestTimestampParityAcrossAnalyzers` 用含 9 位小数时间戳的同一语料，timeline、
  errs、session-stats 三条路径都报出同一窗口 `from=2026-01-01T00:30:00Z / to=2026-01-02T01:00:00Z`；
  `TestTimestampParityDropsUnparseableEverywhere`（负臂）三条路径对不可解析语料一致地报无窗口。
- 「一份格式表」回归守卫：`TestSessionTimestampLayoutIsDeclaredOnce` 扫描模块内 production `.go`；
  变异实测 —— 临时新增 `internal/analysis/zz_scratch_duplayout.go` 声明该 layout 字面量 → 测试 FAIL 并点名该文件；
  删除后 → PASS。
- 审计反证：临时把共享表缩回 2 项（去掉 `time.RFC3339Nano`）→ parity 测试仍 PASS，佐证「行为分歧不成立」的结论。

## ADR-007 轴记录
该轴仍暗,理由:archguard detectDuplicates 只解析 TS/JS，对 Go 根 internal 实测 scannedFiles=0，L_D 取不到可比读数

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-dup-timestamp-format-policy`（routine `architecture-analysis`，runId `architecture-analysis-1794158973523`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analysis/timeline.go`
- `internal/analyzer/timeline/timeline.go`
- `internal/analyzer/errs/errors_analysis.go`
- `internal/query/stats/stats.go`
- `internal/types/timestamp.go`
- `internal/types/timestamp_test.go`
- `internal/analysis/timestamp_parity_test.go`
- `internal/analysis/service_time_range_test.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-timestamp-format-policy.md`