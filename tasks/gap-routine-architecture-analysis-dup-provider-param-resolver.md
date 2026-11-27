---
id: gap-routine-architecture-analysis-dup-provider-param-resolver
title: "architecture-analysis: Byte-identical omitted-provider resolver (31
  normalized tokens, 6 statements) implemented twice, and both doc comments
  claim to be the DIR-073 single source "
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
Byte-identical omitted-provider resolver (31 normalized tokens, 6 statements) implemented twice, and both doc comments claim to be the DIR-073 single source of truth.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1794072555549` · ts `2026-11-07T17:29:15.549Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`ProviderParam`、`stageProviderArg`
- 涉及文件：
- `internal/mcp/executor/dispatch/params.go:14`
- `internal/mcp/query/stage/stage.go:24`
- kind：`duplication`
- verdict：`duplicate-with-drift`

## Requested action
Put one resolver in internal/config (both packages already import it) and delegate both call sites; AC: one implementation remains and go test ./internal/mcp/... ./internal/config/... passes.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-07T17:29:15.549Z

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `dup-provider-param-resolver`（routine `architecture-analysis`，runId `architecture-analysis-1794072555549`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/executor/dispatch/params.go`
- `internal/mcp/query/stage/stage.go`
- `internal/config/provider.go`
- `internal/config/provider_test.go`
- `tasks/gap-routine-architecture-analysis-dup-provider-param-resolver.md`

## Evidence
- 处置=修掉。唯一实现落在 `internal/config/provider.go` 的 `config.ResolveProvider(value interface{}) string`（显式 claude/codex/all 原样返回，omitted/empty/非字符串回落到 `OmittedProviderDefault()`）。`dispatch.ProviderParam` 与 `stage.stageProviderArg` 的 3 语句逐字重复体已删除，各留一行 `return config.ResolveProvider(args["provider"])` 委托；`args["provider"]` 读取留在各自包内，使 DIR-045 schema/handler param-wiring gate 仍能从 handler 可达地看到该参数（把 map 读取搬进 internal/config 会让 `get_session_directory`/`get_session_metadata` 被判 unwired）。
- `grep -rn '\["provider"\]\.(string)' internal/ cmd/ | grep -v _test.go` → 0 行；`internal/mcp/executor/dispatch` 与 `internal/mcp/query/stage` 中 `OmittedProviderDefault()` 直接调用 → 0 行。
- go/ast 语句数复算（develop blob vs 修复后工作树）：pre-fix `ProviderParam`=3、`stageProviderArg`=3（合计 6，与 finding 一致）；post-fix 两个委托各 1，唯一 resolver 3。
- L_G go/ast: resolver_implementations=1 duplicate_copies=0 shim_statements=1 (pre-fix each_copy=3 / 31 normalized tokens)
- `go test ./internal/mcp/... ./internal/config/...` → exit 0（`internal/config ok`、`internal/mcp/tools ok`、`internal/mcp/pipeline ok` 等全绿）。
- 新增回归：`internal/config/provider_test.go` 的 `TestResolveProvider` 覆盖显式透传、空串、nil、非字符串回落（默认值先 `SwapProcessDefault("codex")`，证明真的读进程默认而非硬编码 claude）。