---
id: gap-routine-architecture-analysis-god-module-serve-view
title: "architecture-analysis: package fan-in is structural (shared render
  leaf), but two files remain >1300 lines mixing per-domain card renderers, page
  styles, markdown, and nav chrome —"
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
package fan-in is structural (shared render leaf), but two files remain >1300 lines mixing per-domain card renderers, page styles, markdown, and nav chrome — the documented follow-on increment from task god-package-serve-view-fanin-516 (done)

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796343923635` · ts `2026-12-04T00:25:23.635Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`renderDashboardPage`、`renderGoalCard`、`renderTaskCard`、`renderMarkdown`、`pageStyles`、`shellStyles`
- 涉及文件：
- `packages/quay/src/serve/view/serve-dashboard.ts:1`
- `packages/quay/src/serve/view/serve-render.ts:1`
- `packages/quay/src/serve/view/serve-live-cell.ts:1`
- kind：`god-package`
- verdict：`god-package: serve/view fanIn=516 (repo max) fanOut=193, 7 files / 84 entities; serve-dashboard.ts 1468 lines, serve-render.ts 1310 lines`

## Requested action
continue the increment: split serve-render.ts into styles / markdown / nav-chrome modules and move the remaining per-domain card renderers out of serve-dashboard.ts

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-04T00:25:23.635Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-module-serve-view`（routine `architecture-analysis`，runId `architecture-analysis-1796343923635`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `packages/quay/src/serve/view/serve-dashboard.ts`
- `packages/quay/src/serve/view/serve-render.ts`
- `packages/quay/src/serve/view/serve-live-cell.ts`
- `tasks/gap-routine-architecture-analysis-god-module-serve-view.md`