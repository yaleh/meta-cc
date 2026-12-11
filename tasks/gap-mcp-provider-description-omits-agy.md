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
- [ ] `tools/list` 中每个含 provider 参数的工具描述都包含 agy。
- [ ] 描述由 `selection.Names()` 派生，新增 provider 时无需再改三处。
- [ ] 测试断言 14 个工具全部命中；旧文本不再出现。
- [ ] 文档与 live schema 一致。

## Definition of Done
- [ ] 调用方模型可从 schema 发现 `provider:"agy"`。
- [ ] 测试在干净 checkout 可重复。

## Touches
- tasks/gap-mcp-provider-description-omits-agy.md
- internal/mcp/tools/tools.go
- internal/mcp/tools/tooldefs_files.go
- internal/mcp/tools/tools_test.go
- docs/guides/mcp.md