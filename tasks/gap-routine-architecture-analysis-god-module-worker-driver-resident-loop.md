---
id: gap-routine-architecture-analysis-god-module-worker-driver-resident-loop
title: "architecture-analysis: worker-driver.ts is 7,156 lines / 176 exports;
  runResidentLoop alone starts at :5829 and contains the round-ledger closures
  writeRound (:5984) and writeError"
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
worker-driver.ts is 7,156 lines / 176 exports; runResidentLoop alone starts at :5829 and contains the round-ledger closures writeRound (:5984) and writeErrorRound (:6044), while the mechanical fan-in half was already extracted to worker-fan-in.ts (4,382 lines).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793640438755` · ts `2026-11-02T17:27:18.755Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`runResidentLoop`、`writeRound`、`writeErrorRound`、`LiveStateProjection`、`runAutoTightenPass`
- 涉及文件：
- `plugin/scripts/worker-driver.ts:5829`
- `plugin/scripts/worker-driver.ts:5984`
- `plugin/scripts/worker-driver.ts:6044`
- `plugin/scripts/worker-driver.ts:645`
- `plugin/scripts/worker-fan-in.ts:1`
- kind：`god-module`
- verdict：`confirmed`

## Requested action
Execute the already-scoped first slice from gap-worker-driver-resident-loop-decomposition-discovery: move writeRound/writeErrorRound into plugin/scripts/worker-round-ledger.ts (landing concern ④), then slice the state-machine concern; do not touch dispatch decision/execution (control spine). Testable AC: worker-driver.ts line count drops by >=300 and worker-round-ledger.ts unit tests cover both writers with worker-driver re-exporting them unchanged.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-02T17:27:18.755Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-module-worker-driver-resident-loop`（routine `architecture-analysis`，runId `architecture-analysis-1793640438755`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `plugin/scripts/worker-driver.ts`
- `plugin/scripts/worker-fan-in.ts`
- `tasks/gap-routine-architecture-analysis-god-module-worker-driver-resident-loop.md`