---
id: gap-routine-architecture-analysis-dup-first-non-empty-helper
title: "architecture-analysis: Exact 8-line body match (whitespace-normalized):
  store.FirstNonEmpty is documented as the shared implementation, yet rollout
  keeps a private byte-identical c"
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
Exact 8-line body match (whitespace-normalized): store.FirstNonEmpty is documented as the shared implementation, yet rollout keeps a private byte-identical copy.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1795911847447` · ts `2026-11-29T00:24:07.447Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`firstNonEmpty`、`FirstNonEmpty`
- 涉及文件：
- `internal/provider/codex/rollout/items.go:209`
- `internal/provider/codex/store/store.go:405`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Delete rollout's firstNonEmpty and call one shared implementation (store.FirstNonEmpty, or move the helper to a neutral shared package if a rollout->store edge is undesirable); AC: exactly one non-test implementation remains and go test ./internal/provider/codex/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-29T00:24:07.447Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-first-non-empty-helper`（routine `architecture-analysis`，runId `architecture-analysis-1795911847447`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 处置
复核确认：`store.FirstNonEmpty`（store.go:405）的注释明确自称是 shared implementation，而
`rollout.firstNonEmpty`（items.go:209）是逐字相同的 8 行私有副本，仅 doc comment 不同。调用点全部在
`rollout/legacy.go`（3 处）。

按 finding 的首选方案修掉：

- 删除 `rollout/items.go` 中的 `firstNonEmpty` 私有实现；
- `rollout/legacy.go` 的 3 个调用点改为 `store.FirstNonEmpty`，并 import `internal/provider/codex/store`；
- `store` 是 codex 树的 leaf（其包注释即如此声明，且不 import rollout），故新增的 rollout→store 边不构成环，
  无需再建中立共享包；
- 没有其它非测试实现残留。

复现读数（行首 `L_D` 形态，可复核）：

- L_D grep: first_non_empty_impls_after=1

核验命令与结果（在本任务 worktree 实跑，go1.24.9）：

```
grep -rn "func [Ff]irstNonEmpty" --include=*.go .
# -> internal/provider/codex/store/store.go:405:func FirstNonEmpty(values ...string) string {
# -> 非测试实现恰 1 处

gofmt -l internal/provider/codex/rollout/          # 无输出
go build ./...                                     # ok
go test ./internal/provider/codex/...              # ok：codex / appserver / rollout / store 全绿
```

## Touches
- `internal/provider/codex/rollout/items.go`
- `internal/provider/codex/rollout/legacy.go`
- `internal/provider/codex/store/store.go`
- `tasks/gap-routine-architecture-analysis-dup-first-non-empty-helper.md`