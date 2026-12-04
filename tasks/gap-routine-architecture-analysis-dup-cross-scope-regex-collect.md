---
id: gap-routine-architecture-analysis-dup-cross-scope-regex-collect
title: "architecture-analysis: both helpers allocate an array, exec a global
  regex in a while-loop pushing group 1, then newline-join; the previous round's
  19-group exemption classified th"
status: todo
labels:
  - gap
  - routine-filed
  - architecture-analysis
parent: null
children: []
extra: {}
---
## Finding
both helpers allocate an array, exec a global regex in a while-loop pushing group 1, then newline-join; the previous round's 19-group exemption classified this non-archive, non-fixture pair as a frozen fixture and missed it

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796343923635` · ts `2026-12-04T00:25:23.635Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`regexBodies`、`fencedBodies`
- 涉及文件：
- `packages/quay/src/core/criterion-fidelity.ts:110`
- `plugin/scripts/shipped-shell-reachability.ts:230`
- kind：`duplication`
- verdict：`duplication: live↔live Type-2 structural clone (hash c85844e3, 73 normalized tokens / 6 statements / 7 savable lines) across the core and plugin/scripts scopes`

## Requested action
extract a shared `collectMatches(re, text)` helper in core and delegate both call sites (plugin/scripts already imports packages/quay/src, so the dependency direction stays acyclic)

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-04T00:25:23.635Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `dup-cross-scope-regex-collect`（routine `architecture-analysis`，runId `architecture-analysis-1796343923635`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `packages/quay/src/core/criterion-fidelity.ts`
- `plugin/scripts/shipped-shell-reachability.ts`
- `tasks/gap-routine-architecture-analysis-dup-cross-scope-regex-collect.md`