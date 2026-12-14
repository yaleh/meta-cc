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
- [x] 每个接受 `provider` 的工具都能用 codebuddy 返回数据。
- [x] `provider:"all"` 结果包含 codebuddy，且不混入其他项目会话。
- [x] 不可读/边界外会话产生可见 warnings，不被静默跳过。

## Definition of Done
- [x] MCP 只读查询从发现到 analysis 全链路可达 codebuddy，无遗漏表面。

## Evidence
- AC1（每个接受 provider 的工具可达 codebuddy）：`go test -v -run 'Codebuddy|CodeBuddy' ./internal/provider/rawfiles/ ./internal/provider/records/ ./internal/mcp/executor/querysessions/ ./internal/mcp/query/discovery/ ./internal/mcp/query/discovery/metadata/` 全 PASS；`TestNewRegistryRegistersCodebuddy` 证明单一 registry 构造点注册 codebuddy，content/signals/pipeline/analysis 共用的 `providerrecords.Build`/`BuildForSession` 因此可达；`TestHandleQuerySessions_Codebuddy_*`（列举/精确 id/scope=session/warnings）、`TestBuildDirectoryResult_Codebuddy`、`TestBuildMetadataResult_Codebuddy` 分别覆盖 query_sessions / get_session_directory / get_session_metadata。analysis 端到端：`TestGetWorkPatterns_CodebuddyProviderReadsTranscripts` 在隔离子目录上让 `get_work_patterns` 读到 codebuddy transcript 的 tool call（其余 provider 全部隔离为不可用）；既有 `TestCodebuddyTokenSignal*` 4 项保持 PASS。`go build ./...` → OK。
- AC2（all 含 codebuddy 且不混项目）：`TestHandleQuerySessions_All_IncludesCodebuddyWithoutCrossProjectMix`（all 结果只有本项目 `sess-a`，同 store 内兄弟项目 `sess-b` 不出现）、`TestBuildDirectoryResult_AllIncludesCodebuddy`、`TestBuildMetadataResult_AllIncludesCodebuddy` → PASS。另修复 host-global store 的边界漏点：未记录 cwd 的 transcript 之前会被 `path.WithinProject` 当作未知而进入任意项目结果（本机 `~/.codebuddy` 实测泄漏 14 个会话）；现在 `SelectCodebuddyFiles` / `FilterSessionsForScope` / `BuildForSession` / query_sessions 均要求精确物理路径匹配或排除不可归属会话，`TestSelectCodebuddyFiles_ExcludesOtherProjectSessions`、`TestSelectCodebuddyFiles_UnknownCWDIsNotAdmittedIntoAProject`、`TestSelectCodebuddyFiles_OnlyUnknownCWDFailsClosed`、`TestHandleQuerySessions_Codebuddy_UnknownCWDIsExcludedWithWarning`、`TestBuild_CodebuddyExcludesUnknownCWDSessions` → PASS。
- AC3（不可读/边界外会话可见 warning）：`TestHandleQuerySessions_Codebuddy_UnreadableTranscriptWarns`（损坏 transcript 记入 warnings，健康会话照常列出）、`TestHandleQuerySessions_Codebuddy_ExactSessionOutsideBoundaryWarns`、`TestHandleQuerySessions_Codebuddy_ExactUnknownCWDWarns`、`TestBuildForSession_CodebuddyUnknownCWDWarns` → PASS，均为具名 warning 而非静默跳过。
- DoD（发现到 analysis 全链路）：`go test ./internal/provider/records/... ./internal/provider/rawfiles/... ./internal/mcp/executor/... ./internal/mcp/query/... ./internal/mcp/pipeline/... ./internal/analysis/...` 全 ok；`go build ./...` OK；`go vet` 上述包 OK。`internal/analysis/loader.go` 无需改动——其非 claude 分支经同一 `rawfiles.NewRegistry` 进入 provider 抽象，注册一行即接通。
- L_G importgraph: new_pkgs=0 import_edges_added=4 cycles=0 window=develop...HEAD

## Touches
- internal/provider/rawfiles/rawfiles.go
- internal/provider/rawfiles/rawfiles_test.go
- internal/provider/rawfiles/codebuddy_test.go (new)
- internal/provider/records/records.go
- internal/provider/records/codebuddy_scope_test.go (new)
- internal/mcp/executor/querysessions/sessions.go
- internal/mcp/executor/querysessions/codebuddy_test.go (new)
- internal/mcp/query/discovery/discovery.go
- internal/mcp/query/discovery/codebuddy_test.go (new)
- internal/mcp/query/discovery/metadata/metadata.go
- internal/mcp/query/discovery/metadata/codebuddy_test.go (new)
- internal/analysis/loader.go
- internal/analysis/codebuddy_test.go (new)
- tasks/CODEBUDDY-005.md