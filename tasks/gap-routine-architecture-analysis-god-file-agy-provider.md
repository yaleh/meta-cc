---
id: gap-routine-architecture-analysis-god-file-agy-provider
title: "architecture-analysis: internal/provider/agy/provider.go is a single
  product file of 1,550 lines (1,154 non-comment) with 49 function declarations,
  mixing four unrelated concerns: "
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
internal/provider/agy/provider.go is a single product file of 1,550 lines (1,154 non-comment) with 49 function declarations, mixing four unrelated concerns: paginated/keyset listing (ListSessionsPage:257, listSessionsPage:263-381 = 119 lines), the SQLite summaries reader (summariesRow:821, summariesReader:894-990, readSummaries:990), transcript parsing (parseTranscript:1235, readTranscriptLines:1273) and turn building (buildTurns:1321-1464 = 144 lines, attachToolResult/mergeStatus/normalizeToolArgs), while every other provider splits these across files (codex: provider.go 287 + store/store.go 305 + appserver/*).

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1797179284597` · ts `2026-12-13T16:28:04.597Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- concept_key：`architecture-analysis|god-file-agy-provider`
- 观测符号：`Provider`、`buildTurns`、`listSessionsPage`、`ListSessionsPage`、`parseTranscript`、`readTranscriptLines`、`summariesReader`
- 涉及文件：
- `internal/provider/agy/provider.go:65`
- `internal/provider/agy/provider.go:263`
- `internal/provider/agy/provider.go:894`
- `internal/provider/agy/provider.go:1235`
- `internal/provider/agy/provider.go:1321`
- kind：`god-file`
- verdict：`confirmed`

## Requested action
Split into provider.go (type + provider interface), sessions.go (cursor/pagination/listing), summaries.go (summariesRow/reader/column scan), transcript.go (parseTranscript/readTranscriptLines/buildTurns + tool-result attachment), models.go (enrichment); AC: go build ./... and go test ./internal/provider/agy/... pass and no file exceeds ~400 non-comment lines.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `architecture-analysis|god-file-agy-provider` 不再以同一 concept_key 复发（同 routine + concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-13T16:28:04.597Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-file-agy-provider`（routine `architecture-analysis`，runId `architecture-analysis-1797179284597`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Evidence
- 复核（2026-12-13，在 worktree 的 `task/gap-routine-architecture-analysis-god-file-agy-provider` 分支上重读 develop 版本的 `internal/provider/agy/provider.go`）：1550 行、非注释 1154 行、49 个函数声明，finding 描述的四个关注点（分页 listing、summaries SQLite 读取、transcript 解析、turn 构建）确实混在同一文件；finding `confirmed`。
- 处置：按 Requested action 拆成 5 个文件（commit `3b7271c`），行为不变。命令与读数（同一 worktree 实跑）：
- `go build ./...` → exit 0
- `go test ./internal/provider/agy/...` → `ok  github.com/yaleh/meta-cc/internal/provider/agy  3.022s`
- 非注释行数（剔除空行与 `//` 注释行）：provider.go=183, sessions.go=314, summaries.go=300, transcript.go=319, models.go=79；最大 319 < 400，无文件超限。
- `gofmt -l internal/provider/agy/` → 无输出；`go vet ./internal/provider/agy/...` → exit 0。
- L_G internal/provider/agy: files=5 max_noncomment_lines=319 god_files_over_400_noncomment=0
- 结论：已修掉（拆分为 5 个不超过 319 非注释行的文件），不是「已有机制在管」。

## Touches
- `internal/provider/agy/provider.go`
- `internal/provider/agy/sessions.go`
- `internal/provider/agy/summaries.go`
- `internal/provider/agy/transcript.go`
- `internal/provider/agy/models.go`
- `tasks/gap-routine-architecture-analysis-god-file-agy-provider.md`