---
id: gap-routine-architecture-analysis-dup-project-legacy-fields
title: "architecture-analysis: Normalized go/ast token scan matches the two
  Items->UserText/AssistantText/ToolCalls projection bodies at 0.98 Jaccard /
  1.00 containment (~230 tokens each);"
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
Normalized go/ast token scan matches the two Items->UserText/AssistantText/ToolCalls projection bodies at 0.98 Jaccard / 1.00 containment (~230 tokens each); the appserver copy's comment justifies duplication by import direction, but both packages already import the leaf internal/conversation, so a neutral home exists.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793899680741` · ts `2026-11-05T17:28:00.741Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`projectLegacyFields`、`turnBuilder.projectLegacyFields`
- 涉及文件：
- `internal/provider/codex/appserver/map.go:345`
- `internal/provider/codex/rollout/builder.go:115`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Move the projection to internal/conversation (e.g. conversation.ProjectLegacyFields(*Turn)) and have both Codex backends call it; AC: exactly one implementation of the Items projection remains and `go test ./internal/provider/codex/... ./internal/conversation/...` passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-05T17:28:00.741Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-project-legacy-fields`（routine `architecture-analysis`，runId `architecture-analysis-1793899680741`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codex/appserver/map.go`
- `internal/provider/codex/rollout/builder.go`
- `tasks/gap-routine-architecture-analysis-dup-project-legacy-fields.md`