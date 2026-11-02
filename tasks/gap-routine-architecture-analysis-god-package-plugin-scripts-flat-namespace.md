---
id: gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace
title: "architecture-analysis: archguard scope 4747cc54 flags plugin/scripts as
  one (root) package of 317 top-level .ts files / 4776 entities / 204,421 lines
  with no domain subdirectories;"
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
archguard scope 4747cc54 flags plugin/scripts as one (root) package of 317 top-level .ts files / 4776 entities / 204,421 lines with no domain subdirectories; the six largest modules alone total 24,282 lines (worker-driver 7156, full-suite-runner 5866, open-semantic-discovery-routine 5668, goal-driver 5238, driver-runtime 5178, quality-gate-driver 4603).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793640438755` · ts `2026-11-02T17:27:18.755Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`runResidentLoop`、`runAutoTightenPass`、`isFinalState`、`withPerFileCpuPreload`、`sha256Of`
- 涉及文件：
- `plugin/scripts/worker-driver.ts:5829`
- `plugin/scripts/full-suite-runner.ts:239`
- `plugin/scripts/open-semantic-discovery-routine.ts:227`
- `plugin/scripts/goal-driver.ts:104`
- `plugin/scripts/driver-runtime.ts:1`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
First add a zero-file-move domain-declaration conformance check, then make build/resolve/check-set/symlink subdirectory-aware and migrate one domain (drivers/ checkers/ routines/ lib/) per task — the flat namespace is load-bearing today (build-plugin-dist glob, resolveKernelSibling, select-static-checks-for-touches glob, 61 symlinks).

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-02T17:27:18.755Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-package-plugin-scripts-flat-namespace`（routine `architecture-analysis`，runId `architecture-analysis-1793640438755`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `plugin/scripts/worker-driver.ts`
- `plugin/scripts/full-suite-runner.ts`
- `plugin/scripts/open-semantic-discovery-routine.ts`
- `plugin/scripts/goal-driver.ts`
- `plugin/scripts/driver-runtime.ts`
- `tasks/gap-routine-architecture-analysis-god-package-plugin-scripts-flat-namespace.md`