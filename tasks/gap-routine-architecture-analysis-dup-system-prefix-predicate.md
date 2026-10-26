---
id: gap-routine-architecture-analysis-dup-system-prefix-predicate
title: "architecture-analysis: Two live byte-identical 22-line predicates carry
  the same 6-entry Claude harness prefix list (a third hardcoded copy sits in
  the internal test); adding a pre"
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
Two live byte-identical 22-line predicates carry the same 6-entry Claude harness prefix list (a third hardcoded copy sits in the internal test); adding a prefix needs three synchronized edits or the two query paths disagree on what counts as a system message.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793003869299` · ts `2026-10-26T08:37:49.299Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`isSystemMessage`、`isSystemAssistantMessage`
- 涉及文件：
- `internal/query/resources/messages.go:193`
- `internal/query/assistant/assistant.go:535`
- `internal/query/assistant/assistant_internal_test.go:150`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move the prefix list and predicate into internal/query/common (or internal/conversation) and have both query subpackages delegate; AC: the command-message prefix literal appears in exactly one non-test Go file and go test ./internal/query/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-26T08:37:49.299Z

## Disposition
- 复核：2026-10-26 在 `task/gap-routine-architecture-analysis-dup-system-prefix-predicate` 上逐字比对 `.quay/routine-findings.jsonl` 第 2 行的 finding（findingId `dup-system-prefix-predicate`、runId `architecture-analysis-1793003869299`、verdict `confirmed`）；两处 `systemPrefixes` 均为 6 项且字节相同，缺陷成立。
- 处置：已修复。新增 `internal/query/common/system_message.go`，6 项前缀表与 `IsSystemMessage` 成为唯一实现；`internal/query/resources/messages.go` 删除 `isSystemMessage`，`internal/query/assistant/assistant.go` 删除 `isSystemAssistantMessage`，两者均改为调用 `common.IsSystemMessage`；`assistant_internal_test.go` 改为直接断言共享谓词。
- 可核读数：`grep -rn --include="*.go" '<command-message>' . | grep -v '_test.go' | wc -l` → `1`（仅 `internal/query/common/system_message.go`）；同命令全量命中仅该文件与两个测试夹具。`go test ./internal/query/...` → 全部 11 个包 `ok`（含 `internal/query/common`、`resources`、`assistant`）。
- 原缺陷的三处同步编辑点已消失：新增/修改前缀只需改 `systemMessagePrefixes` 一处。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-system-prefix-predicate`（routine `architecture-analysis`，runId `architecture-analysis-1793003869299`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Dark axis
- 该轴仍暗,理由:本次为查询层谓词去重，不改变模块分层或依赖图，无 L_D/L_G 读数。

## Touches
- `internal/query/resources/messages.go`
- `internal/query/assistant/assistant.go`
- `internal/query/assistant/assistant_internal_test.go`
- internal/query/common/system_message.go (new)
- `tasks/gap-routine-architecture-analysis-dup-system-prefix-predicate.md`