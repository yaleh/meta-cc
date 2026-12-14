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
- [x] `.quay/routine-findings.jsonl` 中 finding `god-file-codebuddy-provider`（routine `architecture-analysis`，runId `architecture-analysis-1797265711254`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codebuddy/provider.go`
- `internal/provider/codebuddy/transcript.go`
- `internal/provider/codebuddy/builder.go`
- `internal/provider/codebuddy/usage.go`
- `tasks/gap-routine-architecture-analysis-god-file-codebuddy-provider.md`

## 验证记录

复核（AC 1）：develop 上 `internal/provider/codebuddy/provider.go` 实测 799 行 / 597 非注释行（finding 立案时 2026-12-14 为 846/641，树已前移），仍是包内唯一非测试大文件且同时承载 provider API、transcript 解码、token-usage 投影与 item 组装 —— finding 描述成立，verdict `confirmed` 复核通过。

处置（AC 2，修掉）：

- `provider.go` — provider API（Provider、NewProvider、ID/IsAvailable、ListSessions/GetSession/LoadTurns、transcript 解析入口）
- `transcript.go` — 契约记录形状、fail-closed JSONL 读取（readRecords）、parseTranscript、块/参数解码（joinBlocks/decodeArguments/itemStatus）
- `builder.go` — turn/Item 组装状态机（builder、apply、finish、callId 配对与 unmatched 告警、legacy 投影）
- `usage.go` — 三个 usage 面的互斥选择、turn/session 聚合、messageId step 去重
- 偏离说明：请求的 3 拆分中 builder（turn/usage assembly）单项即 363 非注释行，无法同时满足「no file >250 non-comment lines」，故 usage 独立成 `usage.go`（4 文件），职责边界更窄。

读数（非注释行，`git diff develop...HEAD` 后的工作树实测）：

- `provider.go`=81、`transcript.go`=168、`builder.go`=206、`usage.go`=157、`listing.go`=220（未改）；最大 206 ≤ 250。
- 行为不变：拆分前后顶层声明 49/49 逐字保留（纯代码移动，无逻辑改动）。
- `go build ./...` exit 0；`go vet ./internal/provider/codebuddy/` exit 0；`go test ./internal/provider/codebuddy/...` ok；连带 `go test ./internal/mcp/executor/queries/ ./internal/analysis/` ok。

ADR-007 暗轴读数：

- L_G internal/provider/codebuddy: max_nontest_file_noncomment_before=597 max_nontest_file_noncomment_after=206 changed_prod_files=4 nontest_files_after=5 go_test_exit=0 window=develop...HEAD
- L_D diff develop...HEAD: docLines=0 codeLines=1357 ratio=0.000 verdict=PASS
- 备注：`archguard-runner.js`（探针的 L_G 主仪器）对本工作区六个 scope 全部 not-evaluated（其 scope 指向 quay 自身 packages/plugin 路径），故 L_G 取包内实测的非注释行读数；不为 not-evaluated 记 0 cycles。

复发判据：Effect Prediction（`concept_recurs_after_merge=false`）由合并后的 architecture-analysis 例程按同 concept_key 复核，期望后续同 concept_key 记录数为 0。
