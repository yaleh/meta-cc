---
id: gap-routine-architecture-analysis-provider-warnings-triplication
title: "architecture-analysis: Three byte-identical 5-line bodies
  (normalized-body hash) implement the same mutex-guarded defensive copy of
  p.warnings, so a change to warning semantics mus"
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
Three byte-identical 5-line bodies (normalized-body hash) implement the same mutex-guarded defensive copy of p.warnings, so a change to warning semantics must be made in three packages.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1796948877829` · ts `2026-12-11T00:27:57.829Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`Provider.Warnings`
- 涉及文件：
- `internal/provider/claude/provider.go:54`
- `internal/provider/codex/provider.go:114`
- `internal/provider/agy/provider.go:88`
- kind：`duplication`
- verdict：`confirmed`

## Requested action
Extract one shared WarningRecorder type (e.g. internal/provider/warnings.go) embedded by all three Providers; AC: exactly one production definition of the defensive-copy body remains and go test ./internal/provider/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-12-11T00:27:57.829Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `provider-warnings-triplication`（routine `architecture-analysis`，runId `architecture-analysis-1796948877829`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## 处置
复核 + 修掉（不是「已注意到」）：`.quay/routine-findings.jsonl:221` 确有该 finding（findingId `provider-warnings-triplication`，runId `architecture-analysis-1796948877829`，symbols `Provider.Warnings`，verdict `confirmed`），且 develop 上三份 `Warnings()` 的防御性拷贝体（`append([]string(nil), p.warnings...)`，各由 `p.mu` 保护）逐字相同。

- 修法：新增 `provider.WarningRecorder`（`internal/provider/warnings.go`），提供唯一的 `Warnings()` 防御性拷贝实现与 `Record(...string)` 追加实现；claude / codex / agy 三个 Provider 改为内嵌 `provider.WarningRecorder`，删除各自私有的 `mu`+`warnings` 字段、`Warnings()` 方法、`recordWarning`/`addWarnings` 拷贝体，所有告警写入改走提升后的 `p.Record(...)`。codex 的 `p.mu` 保留（仍护 `lastBackend`/`consecutiveFailures`/`circuitOpenUntil`），但告警追加移到锁外、经 recorder 自己的锁完成，原锁序无语义依赖。
- 单一实现实核：`grep -rn 'append(\[\]string(nil), .*warnings' internal --include=*.go | grep -v _test.go` → 仅 `internal/provider/warnings.go:26` 一处；三个 Provider 的 `provider.WarningRecorder` 内嵌点 = 3。
- 测试实核：`go test ./internal/provider/...` → ok（provider / claude / codex / agy 及 codex 子包全绿）；新增 `internal/provider/warnings_test.go` 覆盖空态、按序累积、无参 no-op、防御性拷贝与并发安全；`go vet ./internal/provider/...` 无输出；`gofmt -l internal/provider/` 无输出。
- L_D duplication: warning_copy_defs_before=3 warning_copy_defs_after=1 embedded_providers=3 codeAdded=144 codeDeleted=88 window=develop...HEAD（源码 internal/provider/*.go，含新增 warnings.go 38 行与 warnings_test.go 65 行，不含 task_write 追加的任务记录文件）

## Touches
- `internal/provider/warnings.go`
- `internal/provider/warnings_test.go`
- `internal/provider/claude/provider.go`
- `internal/provider/codex/provider.go`
- `internal/provider/agy/provider.go`
- `tasks/gap-routine-architecture-analysis-provider-warnings-triplication.md`