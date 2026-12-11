---
id: gap-agy-project-boundary-exact-path
title: "projects: 项目边界采用精确物理路径匹配，工作树会话被排除（非 agy 独有）"
status: ready
labels:
  - gap
  - provider
  - project-boundary
parent: null
children: []
extra:
  scope.owner_repo: meta-cc
depends_on:
  - gap-agy-summaries-metadata-columns-unread
  - gap-agy-session-listing-unbounded
  - gap-agy-fts-source-meta-degraded
goal_ac: AC-001
---
## Finding
agy 的项目边界在 `internal/provider/agy/provider.go:147-160` 用 `path.PhysicalPath(session.CWD) != boundary` 做精确匹配。实测 `conversation_summaries.workspace_uris LIKE '%meta-cc%'` 有 17 行，而精确 `["file:///data/home/yale/work/meta-cc"]` 只有 12 行；MCP `query_sessions {provider:"agy"}` 返回 12，排除了 5 个 `meta-cc-worktrees/.../.probe/ws*` 会话。Claude provider 同样按 project 目录精确匹配（`internal/provider/claude/provider.go:74` → `AllTranscriptsFromProject`），Codex 由 cwd 过滤，因此这是**三家共享**的边界语义问题，不是 agy 独有缺陷。

## Proposal
定义并实现统一的 project-boundary 规则（精确路径 vs 前缀/worktree 归属），放在 `internal/locator/path` 的共享 helper 中；三家 provider 一致使用。默认保持精确匹配以维持跨项目隔离，另提供显式的 worktree 归属选项（例如把 `*-worktrees/<task>/...` 归入主仓库），并确保 `meta-cc` 不会误匹配 `meta-cc-other` 之类前缀。

## Plan
1. 在 `internal/locator/path` 增加 `WithinProject(sessionCWD, projectPath) bool`（或等价 API），处理精确、worktree 后缀、前缀误匹配。
2. 三家 provider 改用它；默认行为不变，新增 opt-in 归属。
3. 测试：精确项目、worktree 会话、前缀相似项目、符号链接/物理路径。
4. 文档说明边界语义与 opt-in 开关。

## Acceptance Criteria
- [x] 三家 provider 使用同一 project-boundary helper。
- [x] 默认精确匹配不变；opt-in 时 worktree 会话可归入主项目。
- [x] `meta-cc` 不会误匹配 `meta-cc-other` 或相邻路径。
- [x] 测试覆盖精确/worktree/前缀/物理路径。

## Definition of Done
- [x] 边界行为可预测、跨 provider 一致。
- [x] 测试在干净 checkout 可重复。

## Evidence
- helper：`internal/locator/path/path.go` 新增 `WithinProject` / `WithinProjectWith` / `ProjectPaths` / `WorktreeAttributionEnabled`，默认精确物理路径（Abs+EvalSymlinks、整路径分段比较），opt-in 开关 `META_CC_PROJECT_WORKTREE_ATTRIBUTION=1`。
- agy：`filterByProject` 改用 `path.WithinProject`（工作树根及其任意后代可归属）。
- claude：`ListSessions` / `findSessionFile` 改用 `path.ProjectPaths`（默认仅主项目 corpus，opt-in 时枚举 `<parent>/<base>-worktrees/*` 中带 `.git` 的链接工作树）。
- codex：`DiscoverRolloutSessions` 的 cwd 判定改用 `path.WithinProject`，并在最终 ApplyFilter 前清除已由 helper 判定的 CWD 维度；`query_sessions` 在 opt-in 时清除精确 CWD 下推、列表后统一用 `path.WithinProject` 收口（Codex SQL 无法下推后代谓词）。
- 测试：`internal/locator/path/path_test.go`（精确/工作树/前缀/符号链接/物理路径）、`agy/provider_test.go`、`claude/list_sessions_test.go`、`codex/files/discovery_boundary_test.go`。
- 验证命令（worktree `gap-agy-project-boundary-exact-path`）：
  - `go build ./...` → 通过
  - `go test ./internal/locator/path/... ./internal/provider/... ./internal/mcp/executor/querysessions/...` → 全绿
- 文档：`docs/guides/integration.md` 新增 “Project Boundary and Worktree Attribution”。

## ADR-007 暗轴记录
该轴仍暗,理由:本任务只改路径边界判定与 provider 接线，不涉及包依赖/分层轴的量化读数

## Touches
- tasks/gap-agy-project-boundary-exact-path.md
- internal/locator/path/path.go
- internal/locator/path/path_test.go
- internal/provider/agy/provider.go
- internal/provider/agy/provider_test.go
- internal/provider/claude/provider.go
- internal/provider/claude/discover.go
- internal/provider/claude/list_sessions_test.go
- internal/provider/codex/files/discovery.go
- internal/provider/codex/files/discovery_boundary_test.go
- internal/mcp/executor/querysessions/sessions.go
- docs/guides/integration.md
