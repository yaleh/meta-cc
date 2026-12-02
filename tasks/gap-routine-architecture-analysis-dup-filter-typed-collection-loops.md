---
id: gap-routine-architecture-analysis-dup-filter-typed-collection-loops
title: "architecture-analysis: The two 11-line range/append loops are
  structurally identical modulo element type (types.ToolCall vs
  types.SessionEntry), so filtering semantics can diverge "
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
The two 11-line range/append loops are structurally identical modulo element type (types.ToolCall vs types.SessionEntry), so filtering semantics can diverge between the two ApplyFilter dispatch branches.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796171107276` · ts `2026-12-02T00:25:07.276Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`filterToolCalls`、`filterSessionEntries`
- 涉及文件：
- `internal/filter/filter.go:74`
- `internal/filter/filter.go:107`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Introduce a generic filterSlice[T any](items []T, keep func(T) bool) []T and pass matchesToolCall / matchesSessionEntry; AC: one loop body remains and go test ./internal/filter/... is green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-02T00:25:07.276Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-filter-typed-collection-loops`（routine `architecture-analysis`，runId `architecture-analysis-1796171107276`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/filter/filter.go`
- `internal/filter/filter_test.go`
- `tasks/gap-routine-architecture-analysis-dup-filter-typed-collection-loops.md`

## Evidence
- 复核：`filterToolCalls`（filter.go:74，旧）与 `filterSessionEntries`（filter.go:107，旧）确为逐字相同的 range/append 循环，仅元素类型与谓词不同；两分支行为由既有 `TestApplyFilter_*` 覆盖。
- 处置：FIXED。新增唯一循环体 `filterSlice[T any](items []T, keep func(T) bool) []T`；两个 `filter*` 函数改为只传 `matchesToolCall` / `matchesSessionEntry` 谓词。全包 `result = append` 仅剩 1 处（filterSlice 内），两个重复循环体降为 1。
- 读数：`go test ./internal/filter/...` → `ok github.com/yaleh/meta-cc/internal/filter 0.004s`（exit 0）；`go vet ./internal/filter/...` exit 0；`gofmt -l` 无输出。
- 回归：新增 `TestFilterSlice`，钉住顺序保持、跨元素类型泛化（`[]types.SessionEntry`）与无匹配情形。
- 该轴仍暗,理由:本任务为 internal/filter 单文件去重重构，未运行 L_D/L_G 仪器且改动不含依赖图或文档轴变化

## Blocker

**2026-12-02T00:34:11.873Z — worker 未落地（exited-not-landed）**

- 未落地原因：step=anti-drift: BASELINE-MISMATCH: merge target 'develop' is not a continuation of the project's default branch 'main' — 'develop' (90a9e47f) is NOT a continuation of the project's default branch 'main' (5aa9abd7) — it is 1 commit(s) behind and shares only an old merge base, so a task diff against it is meaningless.
  The develop...HEAD diff is therefore the mainline's divergence, NOT task gap-routine-architecture-analysis-dup-filter-typed-collection-loops's own work; no declaration of ## Touches can satisfy it. This is a BASELINE defect, not an out-of-declared write by the task.
  Remedy: `quay init --force --adopt-branch-model` (preserves the old tip as 'develop-pre-quay-init-<sha>' and re-points 'develop' at 'main'), then re-dispatch the task.
- run_id：wk-prod-anchor
- session_id：9b33988c-c27e-45dc-a663-f68a34fb3afb
