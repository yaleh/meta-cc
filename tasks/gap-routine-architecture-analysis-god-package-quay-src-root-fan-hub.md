---
id: gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub
title: "architecture-analysis: archguard flags packages/quay/src at fanIn 398 /
  fanOut 424 across 30 files / 298 entities (highest non-leaf hub in scope
  075f2c0c); observation.ts is 3,907 "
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
archguard flags packages/quay/src at fanIn 398 / fanOut 424 across 30 files / 298 entities (highest non-leaf hub in scope 075f2c0c); observation.ts is 3,907 lines / 169 exports, init.ts 2,965 / 50, mcp-handlers.ts 1,202 / 11, config-validate.ts 1,028 / 6.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793640438755` · ts `2026-11-02T17:27:18.755Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`classifyConfig`、`upgradeConfigContent`、`liveSessionIdForPid`、`readTaskStatusAtRef`、`registerAllHandlers`
- 涉及文件：
- `packages/quay/src/observation.ts:221`
- `packages/quay/src/init.ts:177`
- `packages/quay/src/init.ts:526`
- `packages/quay/src/mcp-handlers.ts:1084`
- `packages/quay/src/config-validate.ts:1`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Continue DIR-133 extension-point slicing (observation.ts's remaining seams, mcp-handlers by handler domain) and add a fanIn/fanOut ratchet aligned with the existing directory-cycle and architecture-boundaries guards; removing the re-export barrel requires a separate 64-consumer migration decision. Testable AC: no root module exceeds 1,500 lines and a fixture-armed fanIn threshold gate fails on a synthetic over-coupled package.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-02T17:27:18.755Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-package-quay-src-root-fan-hub`（routine `architecture-analysis`，runId `architecture-analysis-1793640438755`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `packages/quay/src/observation.ts`
- `packages/quay/src/init.ts`
- `packages/quay/src/mcp-handlers.ts`
- `packages/quay/src/config-validate.ts`
- `tasks/gap-routine-architecture-analysis-god-package-quay-src-root-fan-hub.md`