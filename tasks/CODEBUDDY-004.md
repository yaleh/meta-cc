---
id: CODEBUDDY-004
title: "codebuddy: selection/config host 默认值与工具描述从 selection 派生"
status: ready
labels:
  - codebuddy
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - CODEBUDDY-002
goal_ac: AC-002
---
## Finding
`internal/provider/selection/selection.go:28` 的 `providers` slice 是唯一真源；`internal/config/provider.go:18-29` 的 `validHosts`/Host 常量决定 `META_CC_HOST` 与 omitted-provider 默认。指南第 7 节指出工具描述是最容易漏的一面：实测 `internal/mcp/tools/tools.go:25` 与 `tooldefs_files.go:31,91` 至今仍写 `"claude", "codex", or "all"`，连 agy 都漏了（`gap-mcp-provider-description-omits-agy`）。CodeBuddy 无已知 host env，必须在注册处显式钉 `META_CC_HOST=codebuddy`。

## Proposal
把 codebuddy 加进 selection/config；所有 provider 参数描述改为从 `selection.Names()` 派生并加测试，顺带修掉 agy 遗漏（这是接入 codebuddy 必需的共享面修正，不是额外重构）。

## Plan
1. `selection.providers` 与 `config.HostCodebuddy`/`validHosts` 加 codebuddy。
2. `tools.go`/`tooldefs_files.go` 描述改为动态生成；`query_session_signals` 等工具描述同步。
3. 测试：invalid-provider 文案含 codebuddy；`META_CC_HOST=codebuddy` 时 omitted→codebuddy，`all` 含 codebuddy；描述包含全部 provider。

## Acceptance Criteria
- [ ] `query_sessions {provider:"codebuddy"}` 被 selection 接受；非法值错误文案列出 codebuddy。
- [ ] `META_CC_HOST=codebuddy` 下省略 provider 解析为 codebuddy；`all` 包含 codebuddy。
- [ ] 所有 provider 描述由 `selection.Names()` 派生，测试断言含 claude/codex/agy/codebuddy。

## Definition of Done
- [ ] 工具 schema 不再硬编码 provider 列表；无硬编码漂移（`rg '"claude", "codex", or "all"' internal/` 无命中）。
- [ ] `make test-scoped PKGS="./internal/provider/... ./internal/config/... ./internal/mcp/tools/..."` 全绿。

## Touches
- internal/provider/selection/selection.go
- internal/provider/selection/selection_test.go
- internal/config/provider.go
- internal/config/provider_test.go
- internal/mcp/tools/tools.go
- internal/mcp/tools/tooldefs_files.go
- tasks/CODEBUDDY-004.md