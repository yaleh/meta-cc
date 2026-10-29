---
id: gap-routine-architecture-analysis-god-package-internal-mcp-response
title: "architecture-analysis: archguard Go Atlas flags internal/mcp/response:
  10 non-test files, 57 functions (> minFunctions=50, reason=tooManyFunctions),
  9 structs; package mixes shape "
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
archguard Go Atlas flags internal/mcp/response: 10 non-test files, 57 functions (> minFunctions=50, reason=tooManyFunctions), 9 structs; package mixes shape inference (shape.go 371 LOC), serialization (adapter/tsv/output_manager) and recipes (222 LOC). AC: split yields >1 package and `go build ./...` + scoped tests still pass.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1793294762773` · ts `2026-10-29T17:26:02.773Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`SerializeResponseTSV`、`DeriveResultShape`、`GenerateRecipes`、`ProjectRecords`、`BuildFileRefResponse`、`BuildEvidenceBundle`、`SelectOutputMode`、`AdaptResponse`
- 涉及文件：
- `internal/mcp/response/shape.go:1`
- `internal/mcp/response/adapter.go:1`
- `internal/mcp/response/output_manager.go:1`
- `internal/mcp/response/recipes.go:1`
- `internal/mcp/response/tsv.go:1`
- kind：`god-package`
- verdict：`confirmed`

## Requested action
Split into response/shape (DeriveResultShape+sample), response/serialize (tsv/adapter/output_manager) and response/recommend (recipes); keep a thin facade.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-10-29T17:26:02.773Z

## Outcome
复核（2026-10-30）确认 finding 属实：拆分前 `internal/mcp/response` 有 57 个函数、10 个非测试文件、9 个 struct，超过 `minFunctions=50`（reason=tooManyFunctions）。已按职责拆分，并保留薄 facade：

- `internal/mcp/response/shape`：ResultShape 推导、bounded sample、field projection
- `internal/mcp/response/recommend`：由 shape 生成并自校验的 jq recipes
- `internal/mcp/response/serialize`：output mode、file_ref envelope、temp file/session cache、TSV/JSON 序列化
- `internal/mcp/response/evidence`：evidence bundle
- `internal/mcp/response/facade.go`：仅 re-export 旧公开面（常量/类型别名/函数变量），自身无逻辑

测试随实现移入各子包；共享 fixture 收进 `internal/mcp/response/internal/fixtures`（仅测试引用，生产代码不导入）。DIR-045 schema/handler 参数接线门原本只静态扫描 `internal/mcp/response` 顶层目录，adapter 的 `output_mode` / `inline_threshold_bytes` 读取移入 `response/serialize` 后需要把该子包加入扫描路径（与既有 executor 子包拆分同一处理方式）。

验证读数（全部在任务 worktree 实跑）：
- `go build ./...` 通过。
- `go test ./internal/mcp/response/... ./cmd/... ./internal/mcp/... ./tests/...` 通过。
- archguard `detect_god_packages`（projectRoot=任务 worktree）重跑：`internal/mcp/response` 已不在 godPackages 结果中。

- L_G archguard: god_package_flags_internal_mcp_response=0 functions_before=57 packages_after_split=4

L_G 读数说明：修复前该包以 tooManyFunctions 入列；修复后同一 projectRoot 下不再入列，原包拆为 4 个职责子包（另加纯 re-export facade）。`cmd/mcp-server`（55 funcs）仍被 archguard 标为 god package，但属于另一个已单独立案的任务主体，不在本任务范围。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-internal-mcp-response`（routine `architecture-analysis`，runId `architecture-analysis-1793294762773`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Touches
- `internal/mcp/response/**`
- `internal/mcp/tools/schema_param_wiring_test.go`
- `tasks/gap-routine-architecture-analysis-god-package-internal-mcp-response.md`