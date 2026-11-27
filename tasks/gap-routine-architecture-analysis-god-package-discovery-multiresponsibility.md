---
id: gap-routine-architecture-analysis-god-package-discovery-multiresponsibility
title: "architecture-analysis: Single 632-line / 17-function package (23.7KB)
  conflates five responsibilities the package doc itself enumerates (directory
  discovery, metadata enumeration, "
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
Single 632-line / 17-function package (23.7KB) conflates five responsibilities the package doc itself enumerates (directory discovery, metadata enumeration, path/scope resolution, JSONL schema documentation, query-template catalogs); moderate-confidence SRP judgment, not an archguard fan-in flag.

载体记录（逐字来源）：`.quay/routine-findings.jsonl` · routine `architecture-analysis` · probe `architecture-analysis` · runId `architecture-analysis-1795738990150` · ts `2026-11-27T00:23:10.150Z`。

该 finding 由例程的机械通道产出，本任务由**同一条通道**依赖 `plugin/scripts/routine-file-gate.ts` 的三道闸
（quality / dedup / rate）机械立案 —— ⛔ 不是由人转抄，也不是由探针自行执行。

- 观测符号：`BuildDirectoryResult`、`buildClaudeDirectoryResult`、`buildCodexDirectoryResult`、`buildAllDirectoryResult`、`BuildMetadataResult`、`buildClaudeMetadataResult`、`buildCodexMetadataResult`、`buildAllMetadataResult`、`resolveProjectPath`、`commonDirectory`、`GetDirectoryForScope`、`CollectDirectoryMetadata`、`claudeJSONLSchema`、`defaultClaudeQueryTemplates`、`codexJSONLSchema`、`codexQueryTemplates`、`CountLines`
- 涉及文件：
- `internal/mcp/query/discovery/discovery.go:1`
- kind：`god-package`
- verdict：`plausible`

## Requested action
Split the schema + query-template blocks and the metadata builders into sibling packages (e.g. discovery/schema, discovery/templates), leaving the discovery dispatch surface small.

## Effect Prediction
- metric: concept_recurs_after_merge
- expected: false
- statement: 修复后 `<none>` 不再以同一 subject 复发（同 concept_key 的后续记录数应为 0）
- recorded_at: 2026-11-27T00:23:10.150Z

## Disposition
- 复核：2026-11-27 在 `task/gap-routine-architecture-analysis-god-package-discovery-multiresponsibility` 上逐字复核 `.quay/routine-findings.jsonl` 中 finding `god-package-discovery-multiresponsibility`（routine `architecture-analysis`、runId `architecture-analysis-1795738990150`、verdict `plausible`）：`internal/mcp/query/discovery` 当时单文件 632 行 / 17 函数 / 1 struct（23.7KB），把包文档自己列出的五类职责——目录发现 / metadata 枚举 / 路径-scope 解析 / JSONL schema 文档 / query-template 目录——塞在同一文件里；SRP 缺陷成立（finding 自身标注为 moderate-confidence 的 SRP 判断，非 archguard fan-in 旗标）。
- 处置：已修复。按 finding 的 Requested action 把非目录职责拆成同级子包：
  - `discovery/paths`：`ResolveProjectPath`、`GetDirectoryForScope`、`CommonDirectory`（路径/scope 解析）
  - `discovery/metadata`：`BuildMetadataResult` + 三个 provider builder + `CountLines`（get_session_metadata 的 metadata 枚举）
  - `discovery/schema`：`ClaudeJSONLSchema`、`CodexJSONLSchema`（JSONL schema 文档，纯数据）
  - `discovery/templates`：`DefaultClaudeQueryTemplates`、`CodexQueryTemplates`（query-template 目录，纯数据）
  - `discovery` 根包只保留目录发现的 dispatch 面（`BuildDirectoryResult` + 三个 directory builder + `CollectDirectoryMetadata`），并以极薄 re-export（`GetDirectoryForScope`、`BuildMetadataResult`、`CountLines`）维持 `query` facade 与 `stage` 包调用方零改动。
- 可核读数（非测试文件数 / 行数 / 函数数 / struct 数；`wc -l` + grep 计数）：根 `discovery` 1 / 248 / 5 / 1（含 3 个 var re-export）；`discovery/paths` 1 / 94 / 3 / 0；`discovery/metadata` 1 / 232 / 5 / 0；`discovery/schema` 1 / 66 / 2 / 0；`discovery/templates` 1 / 63 / 2 / 0。单包最大 248 行 / 5 函数，均远低于 god-package 阈值（files>=10 / funcs>=40 / structs>=15），且每个子包只承担 finding 列举的一种职责。
- 行为等价：dispatch 的非法 provider 错误串逐字保留（新增 `TestBuildDirectoryResultRejectsInvalidProvider` / `TestBuildMetadataResultRejectsInvalidProvider` 钉住）；`CountLines` 逐字迁移并新增 `TestCountLines`；`CommonDirectory` 测试随之迁到 `discovery/paths`；schema / templates 各加 smoke test。
- 测试读数：`go build ./...` 通过；`go vet ./internal/mcp/query/...` 通过；`go test ./internal/mcp/query/... ./cmd/mcp-server/... ./internal/mcp/...` → 全部 `ok`（5 个 discovery 子包各自有独立 `go test` 目标）。

## AC
- [x] `.quay/routine-findings.jsonl` 中 finding `god-package-discovery-multiresponsibility`（routine `architecture-analysis`，runId `architecture-analysis-1795738990150`）所描述的问题被复核并处置
- [x] 处置结论可核：要么修掉，要么写明「已有机制在管、失败在哪一步」，⛔ 不以「已注意到」结案

## DoD
- [x] 上面的判据实跑通过
- [x] ⛔ 探针只立案不执行：本任务若需要跑产出者/修复，由派发链执行，⛔ 不由例程代跑

## Dark axis
- L_D: codeLines=621 docLines=0 ratio=0.000（源码提交 6b4f20b 相对 develop 的 numstat，不含任务记录文件；本次为纯代码搬迁，无文档新增）

## Touches
- `internal/mcp/query/discovery/discovery.go`
- `internal/mcp/query/discovery/discovery_test.go`
- `internal/mcp/query/discovery/metadata/metadata.go`
- `internal/mcp/query/discovery/metadata/metadata_test.go`
- `internal/mcp/query/discovery/paths/paths.go`
- `internal/mcp/query/discovery/paths/paths_test.go`
- `internal/mcp/query/discovery/schema/schema.go`
- `internal/mcp/query/discovery/schema/schema_test.go`
- `internal/mcp/query/discovery/templates/templates.go`
- `internal/mcp/query/discovery/templates/templates_test.go`
- `tasks/gap-routine-architecture-analysis-god-package-discovery-multiresponsibility.md`
