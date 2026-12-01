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

## Disposition

Fixed by this task (commit `f3d347d` on `task/gap-routine-architecture-analysis-god-package-codex-appserver`).

复核（动手前的基线读数，逐项对得上 finding）：在 worktree 上跑 `archguard analyze --lang go` 后
`archguard query --god-packages`，报告 `internal/provider/codex/appserver files=8 structs=20
reasons=['tooManyStructs']` —— 与 finding 的「20 non-test structs across 8 files」一致；protocol.go 独占
12 个 DTO（Envelope/RPCError/ClientInfo/Initialize*/Thread*/Turn/ThreadItem）。

处置：把 12 个 wire DTO 物理迁到新子包 `internal/provider/codex/appserver/protocol`（只 import
`encoding/json`，不碰进程/IO），`appserver` 的 `protocol.go` 只保留 type alias，`Client`/`Process`/
`Backend`/`Version` 仍留在 `appserver`。alias 指向同一类型，包内既有调用点与全部既有测试（client/
backend/map/e2e/version）一行未改即可编译，方法（`Envelope.IsNotification`、`RPCError.Error`、
`ThreadItem.UnmarshalJSON`）随类型留在子包。

读数与验证（在 worktree 上实跑，不是引用）：

- L_G internal/provider/codex/appserver: structs=8 files=8（改动前 structs=20 files=8；archguard tooManyStructs 阈值 = 20）
- L_D internal/provider/codex/appserver/protocol: structs=12 files=1 functions=0
- `archguard query --god-packages`（修复后，`analyze --no-cache` 重算）：godPackages 列表中不再出现 `internal/provider/codex/appserver`（无 tooManyStructs）
- `archguard query --cycles`：`[]`；atlas 边只有 `internal/provider/codex/appserver` → `internal/provider/codex/appserver/protocol` 单向边，无环
- `go build ./...`：通过；`go vet ./internal/provider/codex/...`：通过
- `go test ./internal/provider/...`：全部 ok（appserver 0.538s，含既有 client/backend/map/e2e/version 测试；protocol 子包为纯数据包，无测试文件）
- 新棘轮测试 `TestAppserverStructBudgetIsBelowGodPackageThreshold`、`TestWireProtocolDTOsLiveInProtocolPackage`：通过
- 负向控制：临时塞入 12 个空 struct 使 appserver 达到 20 个，棘轮测试按预期变红并打印 20；删除后恢复绿

本任务未运行 architecture-analysis 探针（探针只立案），修复由派发链执行；下一次探针轮次将以同一指标复核是否复发。

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-01T00:24:37.071Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-codex-appserver`（routine `architecture-analysis`，runId `architecture-analysis-1796084677071`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/provider/codex/appserver/protocol.go`
- `internal/provider/codex/appserver/protocol/protocol.go`
- `internal/provider/codex/appserver/god_package_ratchet_test.go`
- `internal/provider/codex/appserver/client.go`
- `internal/provider/codex/appserver/backend.go`
- `internal/provider/codex/appserver/process.go`
- `internal/provider/codex/appserver/version.go`
- `tasks/gap-routine-architecture-analysis-god-package-codex-appserver.md`
