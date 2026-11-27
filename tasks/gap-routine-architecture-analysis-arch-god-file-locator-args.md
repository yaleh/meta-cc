---
id: gap-routine-architecture-analysis-arch-god-file-locator-args
title: "architecture-analysis: args.go is 622 lines (354 non-comment), 20 funcs,
  0 types — 63% of the package's 994 source lines — mixing subagent/workflow
  transcript-layout classification"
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
args.go is 622 lines (354 non-comment), 20 funcs, 0 types — 63% of the package's 994 source lines — mixing subagent/workflow transcript-layout classification, session-id lookup, project enumeration, recursive filesystem walking and path-hash formatting.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794331812318` · ts `2026-11-10T17:30:12.318Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`SessionLocator.FromSessionID`、`SessionLocator.FromSessionIDScoped`、`SessionLocator.AllSessionsFromProject`、`SessionLocator.AllTranscriptsFromProject`、`subagentTranscriptDepth`、`workflowAgentTranscripts`、`findSessionFilesRecursive`、`formatRoot`、`PathToHash`
- 涉及文件：
- `internal/locator/args.go:126`
- `internal/locator/args.go:222`
- `internal/locator/args.go:314`
- `internal/locator/args.go:376`
- `internal/locator/args.go:449`
- `internal/locator/args.go:512`
- `internal/locator/args.go:565`
- `internal/locator/args.go:588`
- `internal/locator/args.go:601`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split into transcript_paths.go (subagent/workflow predicates + enumerators kept together since they must agree on both layouts), session_lookup.go (FromSessionID*, FromProjectPath, AllSessions*) and path_scan.go (findSessionFilesRecursive, formatRoot, PathToHash); AC: no file exceeds 300 non-comment lines and go test ./internal/locator/... stays green.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-10T17:30:12.318Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `arch-god-file-locator-args`（routine `architecture-analysis`，runId `architecture-analysis-1794331812318`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/locator/args.go`
- `tasks/gap-routine-architecture-analysis-arch-god-file-locator-args.md`