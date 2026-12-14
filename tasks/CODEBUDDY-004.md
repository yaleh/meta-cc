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
- [x] `query_sessions {provider:"codebuddy"}` 被 selection 接受；非法值错误文案列出 codebuddy。
- [x] `META_CC_HOST=codebuddy` 下省略 provider 解析为 codebuddy；`all` 包含 codebuddy。
- [x] 所有 provider 描述由 `selection.Names()` 派生，测试断言含 claude/codex/agy/codebuddy。

## Definition of Done
- [x] 工具 schema 不再硬编码 provider 列表；无硬编码漂移（`rg '"claude", "codex", or "all"' internal/` 无命中）。
- [x] `make test-scoped PKGS="./internal/provider/... ./internal/config/... ./internal/mcp/tools/..."` 全绿。

## Evidence
- AC1：在隔离 HOME 下以 `META_CC_HOST=codebuddy` 启动本 worktree 构建的 MCP server（stdio JSON-RPC）→ `initialize` ok；`tools/call query_sessions {provider:"codebuddy"}` 返回成功（`{"data":[],"mode":"inline",...}`，无 invalid-provider 错误）；`provider:"bogus"` 返回 `invalid provider "bogus": must be "claude", "codex", "agy", "codebuddy", or "all"`。单测 `TestResolveSelectsProviderSet`（codebuddy 行）、`TestResolveRejectsUnknownProvider`、`TestInvalidErrorIsCanonical` PASS。
- AC2：`TestLoadProviderConfig/codebuddy_host` 与 `upper_case_codebuddy_host` 断言 `Load()` 后 `Provider.Default=="codebuddy"` 且 `OmittedProviderDefault()=="codebuddy"`；`TestResolveOmittedFollowsHostDefault` 在 host=codebuddy 下 `Resolve("")`→`[codebuddy]`；`Resolve("all")`→`[claude codex agy codebuddy]`。均 PASS。
- AC3：`TestProviderDescription_DerivesFromSelectionNames` 与 `TestProviderParameterDescriptions_AdvertiseEveryCanonicalProvider` PASS；live `tools/list` 的 query_sessions provider 描述为 `Provider filter: "claude", "codex", "agy", "codebuddy", or "all". …`（由 `selection.Names()` 派生）。
- DoD1：`rg -n '"claude", "codex", or "all"' internal/` → NO_HITS（回归测试用两段字面量拼接该陈旧串，文件本身不再含连续字面量；`tooldefs_files.go`/`tooldefs_query.go` 的枚举 prose 改为 provider-neutral 表述）。
- DoD2：`make test-scoped PKGS="./internal/provider/... ./internal/config/... ./internal/mcp/tools/..."` → `✅ Scoped checks passed`（含 `go build ./...`）；另跑 `go test ./internal/provider/... ./internal/config/... ./internal/mcp/...` 全绿（含 discovery/metadata/providerdispatch/rawfiles/agy 的共享文案钉子更新）。

## Touches
- internal/provider/selection/selection.go
- internal/provider/selection/selection_test.go
- internal/config/provider.go
- internal/config/provider_test.go
- internal/mcp/tools/tools.go
- internal/mcp/tools/tools_test.go
- internal/mcp/tools/tooldefs_files.go
- internal/mcp/tools/tooldefs_query.go
- internal/mcp/query/discovery/discovery_test.go
- internal/mcp/query/discovery/metadata/metadata_test.go
- internal/mcp/query/discovery/providerdispatch/providerdispatch_test.go
- internal/provider/rawfiles/rawfiles_test.go
- internal/provider/rawfiles/rawfiles_host_default_test.go
- internal/provider/agy/provider_test.go
- tasks/CODEBUDDY-004.md

该轴仍暗,理由:本任务只接 provider 选择/config/描述面，无对应暗轴可计数读数
