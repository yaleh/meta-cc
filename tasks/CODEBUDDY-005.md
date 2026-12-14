---
id: CODEBUDDY-005
title: "codebuddy: registry/rawfiles 与全部 MCP 查询表面接线"
status: ready
labels:
  - codebuddy
  - provider
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - CODEBUDDY-003
  - CODEBUDDY-004
goal_ac: AC-002
---
## Finding
`internal/provider/rawfiles/rawfiles.go:47` 的 `NewRegistry` 与 `:109` 的 `SelectAgyFiles` 是现成模板；`ParseProviderFilter` 已委托 selection。`internal/analysis/loader.go:81` 的非 claude 分支统一走 `loadProviderData`，但 `internal/mcp/executor/querysessions/sessions.go` 与 `internal/mcp/query/discovery/{discovery.go,metadata/}` 仍按 provider 枚举，需要显式加入 codebuddy。

## Proposal
在 registry 构造 codebuddy provider；加 `SelectCodebuddyFiles`（失败关闭、按项目边界过滤）；querysessions 的列举/精确 session_id/scope 缩减/warnings、discovery 的 advertised provider 与 per-provider breakdown 全部纳入 codebuddy；warnings 在 analysis 路径被线程化而非丢弃。

## Plan
1. `rawfiles.NewRegistry` 注册 + `SelectCodebuddyFiles` + 单测。
2. `querysessions` 加 codebuddy case（含 status/边界/warnings）。
3. discovery/metadata 的 provider 列表与 breakdown 加 codebuddy。
4. MCP 单测：显式 provider=codebuddy、omitted 默认、all union、损坏/不支持会话诊断。

## Acceptance Criteria
- [ ] 每个接受 `provider` 的工具都能用 codebuddy 返回数据。
- [ ] `provider:"all"` 结果包含 codebuddy，且不混入其他项目会话。
- [ ] 不可读/边界外会话产生可见 warnings，不被静默跳过。

## Definition of Done
- [ ] MCP 只读查询从发现到 analysis 全链路可达 codebuddy，无遗漏表面。

## Touches
- internal/provider/rawfiles/rawfiles.go
- internal/provider/rawfiles/rawfiles_test.go
- internal/mcp/executor/querysessions/sessions.go
- internal/mcp/query/discovery/discovery.go
- internal/mcp/query/discovery/metadata/metadata.go
- internal/analysis/loader.go
- tasks/CODEBUDDY-005.md