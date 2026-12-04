---
id: gap-routine-architecture-analysis-god-module-serve-io
title: "architecture-analysis: a four-file IO package carrying 66 entities —
  git-graph layout, task-graph layout, session routes, and delivery receipts all
  in one directory"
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
a four-file IO package carrying 66 entities — git-graph layout, task-graph layout, session routes, and delivery receipts all in one directory

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796343923635` · ts `2026-12-04T00:25:23.635Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`layoutGitGraph`、`layoutTaskGraph`、`gitGraphClientScript`、`handleSessions`、`sendSessionFrames`
- 涉及文件：
- `packages/quay/src/serve/io/serve-git.ts:1`
- `packages/quay/src/serve/io/serve-sessions.ts:1`
- `packages/quay/src/serve/io/serve-send.ts:1`
- kind：`god-package`
- verdict：`god-package: serve/io fanOut=245, 4 files / 66 entities; serve-git.ts 1203, serve-sessions.ts 772, serve-send.ts 644 lines`

## Requested action
split serve-git.ts into git-graph-layout / task-graph / client-script modules and move the session and send handlers into their own files

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-04T00:25:23.635Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-module-serve-io`（routine `architecture-analysis`，runId `architecture-analysis-1796343923635`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `packages/quay/src/serve/io/serve-git.ts`
- `packages/quay/src/serve/io/serve-sessions.ts`
- `packages/quay/src/serve/io/serve-send.ts`
- `tasks/gap-routine-architecture-analysis-god-module-serve-io.md`