---
id: gap-mcp-provider-description-omits-agy
title: "MCP: 14 个含 provider 参数的工具描述仍写 claude/codex/all，未提 agy"
status: ready
labels:
  - gap
  - mcp
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on: []
goal_ac: AC-001
---
## Finding
对当前 3.10.0 二进制发 `tools/list` 实测：共 18 个工具，其中 14 个声明了 `provider` 参数；这 14 个的 provider 描述**全部**仍是 `Provider filter: "claude", "codex", or "all"`，`agy_mentioned=False`。来源：`internal/mcp/tools/tools.go:23`（StandardToolParameters，被 8 个分析/内容工具复用）与 `internal/mcp/tools/tooldefs_files.go:29,89`（get_session_directory / get_session_metadata 两份副本）。调用方模型因此不知道 `provider:"agy"` 合法。

## Proposal
从 `internal/provider/selection.Names()` 派生 provider 描述，统一更新三处；补充 schema 测试：每个含 provider 参数的工具描述必须包含全部 canonical provider（claude/codex/agy），且不得再出现旧文本 `claude", "codex", or "all`。

## Plan
1. 在 `internal/mcp/tools` 增加 `ProviderDescription()`（从 selection.Names() 生成）。
2. 用其替换 tools.go:23 与 tooldefs_files.go:29,89 的硬编码文案；补充 agy/host 默认说明。
3. 加测试遍历 `GetToolDefinitions()`，断言 14 个 provider 参数描述含全部 provider 名。
4. 更新 `docs/guides/mcp.md` 的 provider 参数说明。

## Acceptance Criteria
- [x] `tools/list` 中每个含 provider 参数的工具描述都包含 agy。
- [x] 描述由 `selection.Names()` 派生，新增 provider 时无需再改三处。
- [x] 测试断言 14 个工具全部命中；旧文本不再出现。
- [x] 文档与 live schema 一致。

## Definition of Done
- [x] 调用方模型可从 schema 发现 `provider:"agy"`。
- [x] 测试在干净 checkout 可重复。

## Evidence
2026-12-11，worktree 分支 `task/gap-mcp-provider-description-omits-agy`；二进制由本分支 `go build ./cmd/mcp-server` 构建后，经 stdio 发 `initialize` + `tools/list` 实测：

- `tools_total=18`，`tools_with_provider=15`，`descriptions_with_canonical_list=14`，`tools_missing_agy=[]`，`tools_with_old_text=[]`。
- live schema 实例：`Provider filter: "claude", "codex", "agy", or "all". When omitted, defaults to the host that launched this MCP server: claude under Claude Code, codex under Codex, agy under Antigravity, claude for standalone installations (META_CC_HOST). ...`
- 当前 develop 的 15 个含 provider 参数工具 = 14 个 provider-filter 工具 + 刻意仅支持 claude 的 `query_turn_cost`。`query_turn_cost` 的描述点名 `"agy"` 为被拒绝值（`A "codex", "agy", or "all" request is rejected ...`），因此 AC1「每个含 provider 参数的工具描述都包含 agy」按字面成立；AC3 的「14 个工具全部命中」指 14 个 provider-filter 工具，测试单独断言 `query_turn_cost` 保持 claude-only 且不被误标为多 provider。
- `go test ./internal/mcp/... ./internal/release/... ./internal/provider/selection/...` 全绿，包含新增 `TestProviderParameterDescriptions_AdvertiseEveryCanonicalProvider`、`TestProviderDescription_DerivesFromSelectionNames`、`TestQueryTurnCost_ProviderDescriptionStaysClaudeOnly`。

## ADR-007 暗轴记录
该轴仍暗,理由:本任务只改 MCP schema 描述文案、测试与文档，不产生结构化重复度/环读数

## Touches
- tasks/gap-mcp-provider-description-omits-agy.md
- internal/mcp/tools/tools.go
- internal/mcp/tools/tooldefs_files.go
- internal/mcp/tools/tooldefs_query.go
- internal/mcp/tools/tools_test.go
- docs/guides/mcp.md