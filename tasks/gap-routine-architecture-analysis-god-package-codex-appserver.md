---
id: gap-routine-architecture-analysis-god-package-codex-appserver
title: "architecture-analysis: archguard god-package flags
  internal/provider/codex/appserver with tooManyStructs: 20 non-test structs
  across 8 files (~1.4k non-test LOC), 12 of them wire-p"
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
archguard god-package flags internal/provider/codex/appserver with tooManyStructs: 20 non-test structs across 8 files (~1.4k non-test LOC), 12 of them wire-protocol DTOs in protocol.go which imports only encoding/json.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796084677071` · ts `2026-12-01T00:24:37.071Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`Envelope`、`RPCError`、`InitializeParams`、`Thread`、`Turn`、`ThreadItem`、`Client`、`Backend`、`Process`、`Version`
- 涉及文件：
- `internal/provider/codex/appserver/protocol.go:18`
- `internal/provider/codex/appserver/protocol.go:100`
- `internal/provider/codex/appserver/protocol.go:132`
- `internal/provider/codex/appserver/client.go:28`
- `internal/provider/codex/appserver/backend.go:148`
- `internal/provider/codex/appserver/process.go:29`
- `internal/provider/codex/appserver/version.go:23`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Extract protocol.go DTOs (Envelope/RPCError/Initialize*/Thread*/Turn/ThreadItem) into appserver/protocol, leaving Client/Process/Backend in appserver; AC: appserver imports appserver/protocol with no cycle, package build + tests green, god-package detector no longer reports tooManyStructs.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-01T00:24:37.071Z

## AC
- [ ] `.quay/routine-findings.jsonl` 中 finding `god-package-codex-appserver`（routine `architecture-analysis`，runId `architecture-analysis-1796084677071`）所描述的问题被复核并处置
- [ ] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [ ] 上面的判据实跑通过
- [ ] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codex/appserver/protocol.go`
- `internal/provider/codex/appserver/client.go`
- `internal/provider/codex/appserver/backend.go`
- `internal/provider/codex/appserver/process.go`
- `internal/provider/codex/appserver/version.go`
- `tasks/gap-routine-architecture-analysis-god-package-codex-appserver.md`