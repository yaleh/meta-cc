---
id: gap-routine-architecture-analysis-arch-dup-errors-stats-timerange
title: "architecture-analysis: AnalyzeErrorsStats repeats AnalyzeErrors' 23-line
  entry timestamp-to-TimeRange block verbatim (lines 51-68 vs 170-187; pair
  similarity 0.859) plus the same e"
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
AnalyzeErrorsStats repeats AnalyzeErrors' 23-line entry timestamp-to-TimeRange block verbatim (lines 51-68 vs 170-187; pair similarity 0.859) plus the same error-classification loop, so a parse or classification fix must land twice.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794158973523` · ts `2026-11-08T17:29:33.523Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`AnalyzeErrors`、`AnalyzeErrorsStats`
- 涉及文件：
- `internal/analyzer/errs/errors_analysis.go:43`
- `internal/analyzer/errs/errors_analysis.go:164`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract entryTimeRange(entries) and one shared error-grouping scan; AC: each block exists once, go test ./internal/analyzer/errs/... green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-08T17:29:33.523Z

## Disposition
修复（fixed）。抽取 `entryTimeRange(entries)` 与共享的 `scanErrors(toolCalls, onError)`，两个入口各调用一次：
- 入口时间戳 → TimeRange 解析块：由 2 处 → 1 处（`internal/analyzer/errs/errors_analysis.go`）。
- 错误过滤/分类/分组扫描：由 2 处 → 1 处；`onError` 回调只让 `AnalyzeErrors` 在同一趟收集有界 example 文本，`AnalyzeErrorsStats` 传 nil（保持无 example）。
- 行为不变：`go test ./internal/analyzer/errs/...` 绿；`go build ./...` 通过；`go vet ./internal/analyzer/errs/...` 干净；`gofmt -l` 无输出。
- 证据提交：`7075d9b`（task 分支）。

ADR-007 dark-axis 读数（仓库自带 `phase-declare --ld-reading` 对本次提交 numstat 计算，可复现：numstat `82 80 internal/analyzer/errs/errors_analysis.go`）：
- L_D docLines=0 codeLines=162 ratio=0.000 verdict=PASS

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `arch-dup-errors-stats-timerange`（routine `architecture-analysis`，runId `architecture-analysis-1794158973523`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/analyzer/errs/errors_analysis.go`
- `tasks/gap-routine-architecture-analysis-arch-dup-errors-stats-timerange.md`

## Blocker

**2026-11-27T04:31:22.692Z — worker 未落地（exited-not-landed）**

- 未落地原因：step=anti-drift-land: BASELINE-MISMATCH: merge target 'develop' is not a continuation of the project's default branch 'main' — 'develop' (87ffd27f) is NOT a continuation of the project's default branch 'main' (37dfdf5d) — it is 1 commit(s) behind and shares only an old merge base, so a task diff against it is meaningless.
  The develop...HEAD diff is therefore the mainline's divergence, NOT task gap-routine-architecture-analysis-arch-dup-errors-stats-timerange's own work; no declaration of ## Touches can satisfy it. This is a BASELINE defect, not an out-of-declared write by the task.
  Remedy: `quay init --force --adopt-branch-model` (preserves the old tip as 'develop-pre-quay-init-<sha>' and re-points 'develop' at 'main'), then re-dispatch the task.
- run_id：wk-prod-anchor
- session_id：3af3f8e6-d268-447f-b27f-2d2e1fe0175f
