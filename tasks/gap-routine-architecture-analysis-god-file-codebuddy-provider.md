---
id: gap-routine-architecture-analysis-god-file-codebuddy-provider
title: "architecture-analysis: 846 lines (641 non-comment), 29 funcs, 18 types
  in the package's only non-test file — the largest non-test Go file in the repo
  (next: 545) and 2.2x the 290 n"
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
846 lines (641 non-comment), 29 funcs, 18 types in the package's only non-test file — the largest non-test Go file in the repo (next: 545) and 2.2x the 290 non-comment lines that triggered arch-god-file-claude-provider; mixes provider API, transcript decoding, token-usage projection and item shaping.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1797265711254` · ts `2026-12-14T16:28:31.254Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- concept_key：`architecture-analysis|god-file-codebuddy-provider`
- 观测符号：`Provider.ListSessions`、`Provider.GetSession`、`Provider.LoadTurns`、`parseTranscript`、`readRecords`、`builder.apply`、`builder.finish`、`rawRecord.usage`
- 涉及文件：
- `internal/provider/codebuddy/provider.go:61`
- `internal/provider/codebuddy/provider.go:339`
- `internal/provider/codebuddy/provider.go:371`
- `internal/provider/codebuddy/provider.go:659`
- `internal/provider/codebuddy/provider.go:777`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split into provider.go (API), transcript.go (decode/read), builder.go (turn/usage assembly), no file >250 non-comment lines; AC go build ./... and go test ./internal/provider/codebuddy/... stay green with unchanged behavior.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `architecture-analysis|god-file-codebuddy-provider` 不再以同一 concept_key 复发（同 routine + concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-14T16:28:31.254Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-file-codebuddy-provider`（routine `architecture-analysis`，runId `architecture-analysis-1797265711254`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codebuddy/provider.go`
- `tasks/gap-routine-architecture-analysis-god-file-codebuddy-provider.md`